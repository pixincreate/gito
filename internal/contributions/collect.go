package contributions

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/pixincreate/gito/internal/config"
)

// Collect checks all sources before it writes or moves an archive.
func Collect(ctx context.Context, cfg Config, dryRun, refresh bool) error {
	sources, err := cfg.sources()
	if err != nil {
		return err
	}
	for i := range sources {
		if err := sources[i].check(ctx, dryRun); err != nil {
			return fmt.Errorf("%s: %w", sources[i].Name, err)
		}
	}
	if dryRun {
		return nil
	}
	root := filepath.Join(cfg.Out, "archive")
	manifest := filepath.Join(root, "sources.json")
	var previous []source
	if err := readJSON(manifest, &previous); err == nil {
		if refresh {
			backup := filepath.Join(cfg.Out, "previous-"+time.Now().UTC().Format("20060102T150405.000000000Z"))
			if err := os.Rename(root, backup); err != nil {
				return err
			}
			if _, err := fmt.Println("Previous archive:", backup); err != nil {
				return err
			}
		} else if !reflect.DeepEqual(previous, sources) {
			return fmt.Errorf("sources or identity changed; use another --out or --refresh")
		}
	} else if !os.IsNotExist(err) {
		return err
	} else if _, err := os.Stat(root); !os.IsNotExist(err) {
		return fmt.Errorf("refusing to use %s without sources.json", root)
	}
	if refresh || previous == nil {
		if err := saveJSON(manifest, sources); err != nil {
			return err
		}
	}
	for _, s := range sources {
		if err := s.collect(ctx, filepath.Join(root, s.Name)); err != nil {
			return fmt.Errorf("%s: %w", s.Name, err)
		}
	}
	if err := Verify(root); err != nil {
		return err
	}
	return Report(root, cfg.Out, "", "", cfg.Themes)
}

func (s source) collect(ctx context.Context, dir string) error {
	path := filepath.Join(dir, "checkpoint.json")
	state := map[string]*progress{"commit": {}, "push": {}, "pr": {}, "issue": {}}
	if err := readJSON(path, &state); err != nil && !os.IsNotExist(err) {
		return err
	}
	for _, kind := range []string{"commit", "push", "pr", "issue"} {
		if state[kind] == nil {
			return fmt.Errorf("invalid checkpoint: %s", path)
		}
	}
	commits := state["commit"]
	var pushes activity
	if s.GitHub {
		file := filepath.Join(dir, "pushes.json")
		if err := readJSON(file, &pushes); os.IsNotExist(err) {
			pushes, err = s.pushes(ctx)
			if err != nil {
				return err
			}
			if err := saveJSON(file, pushes); err != nil {
				return err
			}
		} else if err != nil {
			return err
		}
	}
	if !commits.Done {
		if err := s.history(ctx, dir, pushes, commits, state["push"]); err != nil {
			return err
		}
		if err := saveJSON(path, state); err != nil {
			return err
		}
	}
	if !s.GitHub {
		return nil
	}
	if commits.Linked < 0 || commits.Linked > len(commits.Saved) {
		return fmt.Errorf("invalid link offset: %s", path)
	}
	for batch := range slices.Chunk(commits.Saved[commits.Linked:], 40) {
		if err := s.link(ctx, dir, batch); err != nil {
			return err
		}
		commits.Linked += len(batch)
		if err := saveJSON(path, state); err != nil {
			return err
		}
	}
	for _, kind := range []string{"pr", "issue"} {
		for !state[kind].Done {
			if err := s.scanPage(ctx, dir, kind, pushes, state[kind]); err != nil {
				return err
			}
			if err := saveJSON(path, state); err != nil {
				return err
			}
		}
	}
	return nil
}

// Verify checks local records against the saved inventory without network access.
func Verify(root string) error {
	var sources []source
	if err := readJSON(filepath.Join(root, "sources.json"), &sources); err != nil {
		return err
	}
	if len(sources) == 0 {
		return fmt.Errorf("empty source list")
	}
	for _, s := range sources {
		if !config.ValidRepo(s.Name) || strings.ToLower(s.Name) != s.Name || filepath.Clean(s.Name) != s.Name {
			return fmt.Errorf("invalid source name: %q", s.Name)
		}
		dir := filepath.Join(root, s.Name)
		var state map[string]progress
		if err := readJSON(filepath.Join(dir, "checkpoint.json"), &state); err != nil {
			return err
		}
		for _, kind := range []string{"commit", "push", "pr", "issue"} {
			if !s.GitHub && kind != "commit" {
				continue
			}
			stats := state[kind]
			if !stats.Done || (kind == "commit" && s.GitHub && stats.Linked != len(stats.Saved)) {
				return fmt.Errorf("%s %s incomplete; resume collection", s.Name, kind)
			}
			if len(stats.Gaps) > 0 || ((kind == "pr" || kind == "issue") && stats.Scanned != stats.Expected) {
				if _, err := fmt.Fprintf(os.Stderr, "Warning: %s %s: %d/%d scanned, %d items with gaps. See checkpoint.json.\n", s.Name, kind, stats.Scanned, stats.Expected, len(stats.Gaps)); err != nil {
					return err
				}
			}
			seen := map[string]bool{}
			for _, key := range stats.Saved {
				if !filepath.IsLocal(key) || filepath.Base(key) != key || seen[key] {
					return fmt.Errorf("invalid or duplicate %s key: %q", kind, key)
				}
				seen[key] = true
				path := filepath.Join(dir, kind, key, "data.json")
				var r record
				if err := readJSON(path, &r); err != nil {
					return err
				}
				if r.Repo != s.Name || r.Kind != kind || r.key() != key || len(r.Evidence) == 0 || (r.Attribution != "confirmed" && r.Attribution != "uncertain") {
					return fmt.Errorf("invalid record: %s", path)
				}
			}
			files, err := filepath.Glob(filepath.Join(dir, kind, "*", "data.json"))
			if err != nil {
				return err
			}
			if len(files) != len(seen) {
				return fmt.Errorf("%s: unexpected %s record count", s.Name, kind)
			}
		}
		if _, err := fmt.Println("Verified", s.Name); err != nil {
			return err
		}
	}
	return nil
}
