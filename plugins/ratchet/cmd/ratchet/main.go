package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"

	"github.com/Helms-AI/ratchet/internal/engine"
	"github.com/Helms-AI/ratchet/internal/mcp"
)

const version = "0.1.0"

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintf(os.Stderr, "ratchet: %v\n", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 || args[0] == "-h" || args[0] == "--help" || args[0] == "help" {
		printUsage()
		return nil
	}

	sub := args[0]
	rest := args[1:]
	ctx := context.Background()

	switch sub {
	case "version", "--version":
		fmt.Printf("ratchet %s\n", version)
		return nil

	case "mcp":
		fs := flag.NewFlagSet("mcp", flag.ContinueOnError)
		repo := fs.String("repo", "", "Default repository root")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		return mcp.NewServer(*repo).ServeStdio(ctx, os.Stdin, os.Stdout)

	case "init":
		fs := flag.NewFlagSet("init", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		specFile := fs.String("file", "", "Path to JSON InitInput spec (or '-' for stdin)")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if *specFile == "" {
			return fmt.Errorf("init requires --file <path|->")
		}
		var raw []byte
		var err error
		if *specFile == "-" {
			raw, err = readAllStdin()
		} else {
			raw, err = os.ReadFile(*specFile)
		}
		if err != nil {
			return err
		}
		var in engine.InitInput
		if err := json.Unmarshal(raw, &in); err != nil {
			return fmt.Errorf("parse init spec: %w", err)
		}
		c, err := engine.New(*repo).Init(ctx, in)
		if err != nil {
			return err
		}
		return printJSON(c)

	case "check":
		fs := flag.NewFlagSet("check", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		slug := fs.String("slug", "", "Campaign slug (omit to check all active campaigns)")
		asJSON := fs.Bool("json", false, "Emit JSON output")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		results, passed, err := engine.New(*repo).Check(ctx, *slug)
		if err != nil {
			return err
		}
		if *asJSON {
			if err := printJSON(map[string]any{"passed": passed, "results": results}); err != nil {
				return err
			}
		} else {
			for _, r := range results {
				icon := "PASS"
				if !r.Passed {
					icon = "FAIL"
				}
				fmt.Printf("[%s] %s (%s): actual=%d ceiling=%d baseline=%d target=%d\n",
					icon, r.Slug, r.MetricName, r.Actual, r.CurrentCeiling, r.Baseline, r.Target)
				if r.Error != "" {
					fmt.Printf("       error: %s\n", r.Error)
				}
			}
		}
		if !passed {
			os.Exit(2)
		}
		return nil

	case "next":
		fs := flag.NewFlagSet("next", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		slug := fs.String("slug", "", "Campaign slug")
		asJSON := fs.Bool("json", false, "Emit JSON output")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if *slug == "" {
			return fmt.Errorf("next requires --slug <slug>")
		}
		out, err := engine.New(*repo).NextBrief(*slug)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(out)
		}
		if !out.HasNext {
			fmt.Println(out.Message)
			return nil
		}
		fmt.Print(out.Brief)
		return nil

	case "start":
		fs := flag.NewFlagSet("start", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		slug := fs.String("slug", "", "Campaign slug")
		sliceID := fs.String("slice", "", "Slice ID")
		worker := fs.String("worker", "", "Worker name")
		branch := fs.String("branch", "", "Branch name")
		wt := fs.String("worktree", "", "Worktree path")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		s, err := engine.New(*repo).StartSlice(engine.StartSliceInput{
			Slug:         *slug,
			SliceID:      *sliceID,
			WorkerName:   *worker,
			Branch:       *branch,
			WorktreePath: *wt,
		})
		if err != nil {
			return err
		}
		return printJSON(s)

	case "verify":
		fs := flag.NewFlagSet("verify", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		slug := fs.String("slug", "", "Campaign slug")
		sliceID := fs.String("slice", "", "Slice ID")
		asJSON := fs.Bool("json", false, "Emit JSON output")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		out, err := engine.New(*repo).VerifySlice(ctx, *slug, *sliceID)
		if err != nil {
			return err
		}
		if *asJSON {
			if err := printJSON(out); err != nil {
				return err
			}
		} else {
			fmt.Print(out.PRBody)
		}
		if !out.Passed {
			return fmt.Errorf("%s", out.FailureReason)
		}
		return nil

	case "advance":
		fs := flag.NewFlagSet("advance", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		slug := fs.String("slug", "", "Campaign slug")
		sliceID := fs.String("slice", "", "Slice ID")
		prNum := fs.Int("pr", 0, "Merged PR number")
		prURL := fs.String("pr-url", "", "Merged PR URL")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		c, err := engine.New(*repo).AdvanceSlice(ctx, engine.AdvanceSliceInput{
			Slug:     *slug,
			SliceID:  *sliceID,
			PRNumber: *prNum,
			PRURL:    *prURL,
		})
		if err != nil {
			return err
		}
		return printJSON(c)

	case "status":
		fs := flag.NewFlagSet("status", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		slug := fs.String("slug", "", "Campaign slug")
		asJSON := fs.Bool("json", false, "Emit JSON output")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if *slug == "" {
			return fmt.Errorf("status requires --slug <slug>")
		}
		st, err := engine.New(*repo).Status(ctx, *slug)
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(st)
		}
		fmt.Printf("%s (%s) — %s\n", st.Campaign.Title, st.Campaign.Slug, st.Campaign.Status)
		fmt.Printf("Ratchet %s: baseline=%d ceiling=%d actual=%d target=%d (%d%% complete)\n",
			st.Campaign.Ratchet.Name, st.Campaign.Ratchet.Baseline, st.Campaign.Ratchet.CurrentCeiling,
			st.LiveCheck.Actual, st.Campaign.Ratchet.Target, st.ProgressPercent)
		fmt.Printf("Slices: %d/%d merged (next: %s)\n", st.MergedSlices, st.TotalSlices, st.NextSliceID)
		return nil

	case "list":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		repo := fs.String("repo", ".", "Repository root")
		asJSON := fs.Bool("json", false, "Emit JSON output")
		if err := fs.Parse(rest); err != nil {
			return err
		}
		list, err := engine.New(*repo).List()
		if err != nil {
			return err
		}
		if *asJSON {
			return printJSON(list)
		}
		if len(list) == 0 {
			fmt.Println("No ratchet campaigns found in .ratchet/.")
			return nil
		}
		for _, c := range list {
			fmt.Printf("%-28s %-10s ceiling=%d/%d target=%d\n",
				c.Slug, c.Status, c.Ratchet.CurrentCeiling, c.Ratchet.Baseline, c.Ratchet.Target)
		}
		return nil

	default:
		return fmt.Errorf("unknown subcommand %q (run 'ratchet --help')", sub)
	}
}

func printUsage() {
	fmt.Printf(`ratchet %s — Universal cross-harness coordinator, swarm, and monotonic ratchet engine

Usage:
  ratchet <command> [flags]

Commands:
  init      Initialize a campaign from JSON spec (--file <path|->)
  check     Verify monotonic ratchet ceilings (--slug <slug> | all active, --json)
  next      Render the deterministic 5-step worker brief for the next slice (--slug <slug>)
  start     Mark a slice in_progress with worker/branch/worktree metadata
  verify    Verify slice ratchet reduction + deletions and render PR body
  advance   Record merged PR and monotonically lower campaign ceiling
  status    Show live campaign burndown and slice progress (--slug <slug>)
  list      List all campaigns in .ratchet/
  mcp       Start the zero-dependency JSON-RPC 2.0 MCP server over stdio
  version   Print version
`, version)
}

func printJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func readAllStdin() ([]byte, error) {
	return os.ReadFile("/dev/stdin")
}
