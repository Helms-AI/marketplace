package core

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	CampaignDirName = ".ratchet"
	SchemaVersionV1 = "ratchet.campaign@1"
)

var validSlugRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

// Store persists campaigns atomically under <repoRoot>/.ratchet/<slug>.json.
type Store struct {
	repoRoot string
}

// NewStore creates a campaign store bound to repoRoot.
func NewStore(repoRoot string) *Store {
	return &Store{repoRoot: repoRoot}
}

// ValidateSlug checks that a campaign slug is safe for filenames and branches.
func ValidateSlug(slug string) error {
	if !validSlugRe.MatchString(slug) {
		return fmt.Errorf("invalid campaign slug %q: must be lowercase kebab-case (a-z, 0-9, -)", slug)
	}
	return nil
}

// Dir returns the .ratchet directory path.
func (s *Store) Dir() string {
	return filepath.Join(s.repoRoot, CampaignDirName)
}

// CampaignPath returns the JSON file path for a given slug.
func (s *Store) CampaignPath(slug string) (string, error) {
	if err := ValidateSlug(slug); err != nil {
		return "", err
	}
	return filepath.Join(s.Dir(), slug+".json"), nil
}

// Save writes a campaign atomically using a temporary file + rename.
func (s *Store) Save(c *Campaign) error {
	if c == nil {
		return errors.New("campaign is nil")
	}
	path, err := s.CampaignPath(c.Slug)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(s.Dir(), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", s.Dir(), err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("marshal campaign %s: %w", c.Slug, err)
	}
	data = append(data, '\n')

	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("write temp campaign %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("commit campaign %s: %w", path, err)
	}
	return nil
}

// Load reads a single campaign by slug.
func (s *Store) Load(slug string) (*Campaign, error) {
	path, err := s.CampaignPath(slug)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read campaign %s: %w", slug, err)
	}
	var c Campaign
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("parse campaign %s: %w", slug, err)
	}
	return &c, nil
}

// List returns all campaigns sorted by slug.
func (s *Store) List() ([]*Campaign, error) {
	entries, err := os.ReadDir(s.Dir())
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []*Campaign{}, nil
		}
		return nil, fmt.Errorf("read %s: %w", s.Dir(), err)
	}
	var slugs []string
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		slugs = append(slugs, strings.TrimSuffix(e.Name(), ".json"))
	}
	sort.Strings(slugs)
	out := make([]*Campaign, 0, len(slugs))
	for _, slug := range slugs {
		c, err := s.Load(slug)
		if err != nil {
			return nil, err
		}
		out = append(out, c)
	}
	return out, nil
}
