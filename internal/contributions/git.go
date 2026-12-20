package contributions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/pixincreate/gito/internal/command"
)

func (s source) git(ctx context.Context, dir string, args ...string) ([]byte, error) {
	var opts []string
	if s.GitHub {
		opts = []string{"-c", "credential.helper=", "-c", "credential.https://github.com.helper=!gh auth git-credential"}
	}
	if dir != "" {
		opts = append(opts, "-C", dir)
	}
	return command.Output(ctx, "git", append(opts, args...)...)
}

func (s source) history(ctx context.Context, dir string, pushes activity, commits, unavailable *progress) (err error) {
	tmp, err := os.MkdirTemp("", "gito-*")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, os.RemoveAll(tmp)) }()
	args := []string{"clone", "-q", "--bare"}
	if s.GitHub {
		args = append(args, "--filter=blob:none")
	}
	if _, err = s.git(ctx, "", append(args, "--", s.URL, tmp)...); err != nil {
		return err
	}
	if s.GitHub {
		if _, err = s.git(ctx, tmp, "fetch", "-q", "origin", "+refs/pull/*/head:refs/pr/*"); err != nil {
			return err
		}
	}
	if err = s.log(ctx, tmp, dir, pushes, commits, "--all"); err != nil {
		return err
	}

	// A force push can remove a commit from every ref.
	missing := maps.Clone(pushes)
	for _, sha := range commits.Saved {
		delete(missing, sha)
	}
	for batch := range slices.Chunk(slices.Sorted(maps.Keys(missing)), 80) {
		objects, err := s.objects(ctx, batch, "oid")
		if err != nil {
			return err
		}
		var targets []string
		for i, sha := range batch {
			if objects[i] != nil {
				targets = append(targets, sha)
				continue
			}
			row := record{commit: commit{OID: sha}}
			data := document{"oid": json.RawMessage(`"` + sha + `"`)}
			if err = s.save(dir, "push", sha, data, s.matches(row, pushes), []string{"Commit unavailable"}); err != nil {
				return err
			}
			unavailable.Saved = append(unavailable.Saved, sha)
		}
		if len(targets) > 0 {
			if _, err = s.git(ctx, tmp, append([]string{"fetch", "-q", "--no-tags", "--depth=2", "origin"}, targets...)...); err != nil {
				return err
			}
			if err = s.log(ctx, tmp, dir, pushes, commits, append([]string{"--no-walk=unsorted"}, targets...)...); err != nil {
				return err
			}
		}
	}
	commits.Done, unavailable.Done = true, true
	_, err = fmt.Printf("%s: saved %d of %d commits, %d push-only records\n", s.Name, len(commits.Saved), commits.Scanned, len(unavailable.Saved))
	return err
}

func (s source) log(ctx context.Context, tmp, dir string, pushes activity, stats *progress, revs ...string) error {
	args := []string{"log", "-z", "--format=%H%x00%P%x00%an%x00%ae%x00%aI%x00%cn%x00%ce%x00%cI%x00%B"}
	log, err := s.git(ctx, tmp, append(append(args, revs...), "--")...)
	if err != nil || len(log) == 0 {
		return err
	}
	for f := range slices.Chunk(strings.Split(strings.TrimSuffix(string(log), "\x00"), "\x00"), 9) {
		if len(f) != 9 || !shaPattern.MatchString(f[0]) {
			return fmt.Errorf("invalid Git log entry")
		}
		stats.Scanned++
		c := commit{OID: f[0], Author: person{Name: f[2], Email: f[3]}, AuthoredDate: f[4], Committer: person{Name: f[5], Email: f[6]}, CommittedDate: f[7], Message: f[8]}
		matches := s.matches(record{commit: c}, pushes)
		if len(matches) == 0 {
			continue
		}
		parents := strings.Fields(f[1])
		base := "--root"
		if len(parents) > 0 {
			base = parents[0]
		}
		diff, err := s.git(ctx, tmp, "diff-tree", "-r", "--no-commit-id", "--no-renames", "--name-status", "-z", base, c.OID, "--")
		if err != nil {
			return err
		}
		files := []map[string]string{}
		for rest := string(diff); rest != ""; {
			status, tail, _ := strings.Cut(rest, "\x00")
			path, tail, ok := strings.Cut(tail, "\x00")
			if !ok {
				return fmt.Errorf("invalid diff for %s", c.OID)
			}
			files = append(files, map[string]string{"status": status, "path": path})
			rest = tail
		}
		row := struct {
			commit
			Parents []string            `json:"parents"`
			Source  string              `json:"source"`
			URL     string              `json:"url,omitempty"`
			Files   []map[string]string `json:"files"`
		}{c, parents, s.URL, "", files}
		if s.GitHub {
			row.URL = "https://github.com/" + s.Name + "/commit/" + c.OID
		}
		buf, err := json.Marshal(row)
		if err != nil {
			return err
		}
		var data document
		if err = json.Unmarshal(buf, &data); err != nil {
			return err
		}
		if err = s.save(dir, "commit", c.OID, data, matches, nil); err != nil {
			return err
		}
		stats.Saved = append(stats.Saved, c.OID)
	}
	return nil
}

func (s source) objects(ctx context.Context, shas []string, fields string) ([]document, error) {
	var query strings.Builder
	for i, sha := range shas {
		if !shaPattern.MatchString(sha) {
			return nil, fmt.Errorf("invalid commit ID")
		}
		fmt.Fprintf(&query, "s%d:object(expression:%q){...on Commit{%s}} ", i, sha, fields)
	}
	data, err := s.query(ctx, query.String())
	if err != nil {
		return nil, err
	}
	nodes := make([]document, len(shas))
	for i := range nodes {
		if err = json.Unmarshal(data[fmt.Sprintf("s%d", i)], &nodes[i]); err != nil {
			return nil, err
		}
	}
	return nodes, nil
}

func (s source) link(ctx context.Context, dir string, shas []string) error {
	links := connection{"associatedPullRequests", 20, "url", ""}
	nodes, err := s.objects(ctx, shas, "id oid "+links.query(""))
	if err != nil {
		return err
	}
	for i, node := range nodes {
		path := filepath.Join(dir, "commit", shas[i], "data.json")
		var data document
		if err := readJSON(path, &data); err != nil {
			return err
		}
		var gaps []string
		if node == nil {
			gaps = append(gaps, "Commit not visible in GraphQL")
		} else {
			if err := expand(ctx, node, "Commit", []connection{links}, &gaps); err != nil {
				return err
			}
			data["associatedPullRequests"] = node[links.name]
		}
		if len(gaps) > 0 {
			data["gaps"], err = json.Marshal(gaps)
			if err != nil {
				return err
			}
		}
		if err := saveJSON(path, data); err != nil {
			return err
		}
	}
	return nil
}
