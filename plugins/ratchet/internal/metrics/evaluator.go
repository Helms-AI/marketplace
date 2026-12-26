package metrics

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/Helms-AI/ratchet/internal/core"
)

// Evaluator computes the current metric value for a RatchetSpec against repoRoot.
type Evaluator interface {
	Kind() core.MetricKind
	Evaluate(ctx context.Context, repoRoot string, spec core.RatchetSpec) (core.MetricResult, error)
}

// Registry dispatches metric evaluations by MetricKind (GoF Strategy).
type Registry struct {
	evaluators map[core.MetricKind]Evaluator
}

// NewDefaultRegistry returns a Registry populated with all built-in metric evaluators.
func NewDefaultRegistry() *Registry {
	r := &Registry{evaluators: make(map[core.MetricKind]Evaluator)}
	r.Register(GlobCountEvaluator{})
	r.Register(RegexEvaluator{kind: core.MetricRegexFiles})
	r.Register(RegexEvaluator{kind: core.MetricRegexMatches})
	r.Register(CommandEvaluator{})
	return r
}

// Register adds or replaces an Evaluator for its MetricKind.
func (r *Registry) Register(e Evaluator) {
	r.evaluators[e.Kind()] = e
}

// Evaluate dispatches to the matching Evaluator for spec.Kind.
func (r *Registry) Evaluate(ctx context.Context, repoRoot string, spec core.RatchetSpec) (core.MetricResult, error) {
	ev, ok := r.evaluators[spec.Kind]
	if !ok {
		return core.MetricResult{}, fmt.Errorf("unsupported metric kind %q", spec.Kind)
	}
	return ev.Evaluate(ctx, repoRoot, spec)
}

// GlobCountEvaluator counts files matching Include patterns minus Exclude patterns.
type GlobCountEvaluator struct{}

func (GlobCountEvaluator) Kind() core.MetricKind { return core.MetricGlobCount }

func (GlobCountEvaluator) Evaluate(ctx context.Context, repoRoot string, spec core.RatchetSpec) (core.MetricResult, error) {
	files, err := collectFiles(ctx, repoRoot, spec.Include, spec.Exclude)
	if err != nil {
		return core.MetricResult{}, err
	}
	return core.MetricResult{
		Actual:  len(files),
		Matches: capSamples(files, 25),
	}, nil
}

// RegexEvaluator counts matching files (regex_files) or matching lines (regex_matches).
type RegexEvaluator struct {
	kind core.MetricKind
}

func (e RegexEvaluator) Kind() core.MetricKind { return e.kind }

func (e RegexEvaluator) Evaluate(ctx context.Context, repoRoot string, spec core.RatchetSpec) (core.MetricResult, error) {
	if strings.TrimSpace(spec.Pattern) == "" {
		return core.MetricResult{}, errors.New("regex metric requires non-empty pattern")
	}
	re, err := regexp.Compile(spec.Pattern)
	if err != nil {
		return core.MetricResult{}, fmt.Errorf("invalid regex pattern %q: %w", spec.Pattern, err)
	}
	files, err := collectFiles(ctx, repoRoot, spec.Include, spec.Exclude)
	if err != nil {
		return core.MetricResult{}, err
	}

	total := 0
	var matches []string
	for _, rel := range files {
		if err := ctx.Err(); err != nil {
			return core.MetricResult{}, err
		}
		f, err := os.Open(filepath.Join(repoRoot, rel))
		if err != nil {
			continue
		}
		scanner := bufio.NewScanner(f)
		// Allow long lines up to 1MB.
		scanner.Buffer(make([]byte, 0, 64*1024), 1024*1024)
		lineNo := 0
		fileMatched := false
		for scanner.Scan() {
			lineNo++
			if re.MatchString(scanner.Text()) {
				if e.kind == core.MetricRegexFiles {
					fileMatched = true
					break
				}
				total++
				if len(matches) < 25 {
					matches = append(matches, fmt.Sprintf("%s:%d", rel, lineNo))
				}
			}
		}
		_ = f.Close()
		if e.kind == core.MetricRegexFiles && fileMatched {
			total++
			if len(matches) < 25 {
				matches = append(matches, rel)
			}
		}
	}

	return core.MetricResult{
		Actual:  total,
		Matches: matches,
	}, nil
}

// CommandEvaluator executes a shell command whose last non-empty stdout line is an integer.
type CommandEvaluator struct{}

func (CommandEvaluator) Kind() core.MetricKind { return core.MetricCommand }

func (CommandEvaluator) Evaluate(ctx context.Context, repoRoot string, spec core.RatchetSpec) (core.MetricResult, error) {
	if strings.TrimSpace(spec.Command) == "" {
		return core.MetricResult{}, errors.New("command metric requires non-empty command")
	}
	cmd := exec.CommandContext(ctx, "sh", "-c", spec.Command)
	cmd.Dir = repoRoot
	out, err := cmd.CombinedOutput()
	if err != nil {
		return core.MetricResult{}, fmt.Errorf("metric command failed: %w\n%s", err, strings.TrimSpace(string(out)))
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		s := strings.TrimSpace(lines[i])
		if s == "" {
			continue
		}
		val, convErr := strconv.Atoi(s)
		if convErr != nil {
			return core.MetricResult{}, fmt.Errorf("metric command output %q is not an integer", s)
		}
		return core.MetricResult{Actual: val}, nil
	}
	return core.MetricResult{}, errors.New("metric command produced empty output")
}

// collectFiles walks repoRoot and returns sorted relative slash-paths matching include and not exclude.
func collectFiles(ctx context.Context, repoRoot string, include, exclude []string) ([]string, error) {
	defaultSkipDirs := map[string]bool{
		".git":         true,
		"node_modules": true,
		".build":       true,
		"dist":         true,
		".ratchet":     true,
	}
	var out []string
	err := filepath.WalkDir(repoRoot, func(path string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if err := ctx.Err(); err != nil {
			return err
		}
		rel, err := filepath.Rel(repoRoot, path)
		if err != nil {
			return err
		}
		if rel == "." {
			return nil
		}
		relSlash := filepath.ToSlash(rel)
		if d.IsDir() {
			if defaultSkipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if len(include) > 0 && !matchesAny(relSlash, include) {
			return nil
		}
		if len(exclude) > 0 && matchesAny(relSlash, exclude) {
			return nil
		}
		out = append(out, relSlash)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

// matchesAny supports simple globbing including ** recursive segments.
func matchesAny(relPath string, patterns []string) bool {
	for _, p := range patterns {
		if matchPattern(relPath, filepath.ToSlash(strings.TrimSpace(p))) {
			return true
		}
	}
	return false
}

func matchPattern(path, pattern string) bool {
	if pattern == "" {
		return false
	}
	// Prefix directory shorthand like "scripts/" matches everything under scripts/.
	if strings.HasSuffix(pattern, "/") {
		return strings.HasPrefix(path, pattern)
	}
	reStr := globToRegex(pattern)
	re, err := regexp.Compile(reStr)
	if err != nil {
		return false
	}
	return re.MatchString(path)
}

func globToRegex(glob string) string {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); i++ {
		ch := glob[i]
		switch ch {
		case '*':
			if i+1 < len(glob) && glob[i+1] == '*' {
				if i+2 < len(glob) && glob[i+2] == '/' {
					b.WriteString("(?:.*/)?")
					i += 2
				} else {
					b.WriteString(".*")
					i++
				}
			} else {
				b.WriteString("[^/]*")
			}
		case '?':
			b.WriteString("[^/]")
		case '.', '+', '(', ')', '|', '^', '$', '[', ']', '{', '}', '\\':
			b.WriteByte('\\')
			b.WriteByte(ch)
		default:
			b.WriteByte(ch)
		}
	}
	b.WriteString("$")
	return b.String()
}

func capSamples(in []string, max int) []string {
	if len(in) <= max {
		return in
	}
	return in[:max]
}
