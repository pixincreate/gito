package contributions

import (
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type summary struct {
	Since        string                    `json:"since,omitempty"`
	Until        string                    `json:"until,omitempty"`
	Confirmed    map[string]int            `json:"confirmed"`
	Repositories map[string]map[string]int `json:"repositories"`
	Roles        map[string]int            `json:"roles"`
	Other        map[string]int            `json:"otherAttribution"`
	Reviews      int                       `json:"submittedReviews"`
	Gaps         int                       `json:"recordsWithGaps"`
}

// Legacy records store event IDs instead of dates on the evidence itself.
func (r record) dates() map[string]string {
	dates := map[string]string{"author:" + r.OID: r.AuthoredDate, "committer:" + r.OID: r.CommittedDate}
	for _, row := range r.Commits {
		c := row.Commit
		dates["author:"+c.OID] = c.AuthoredDate
		dates["committer:"+c.OID] = c.CommittedDate
	}
	for _, e := range r.TimelineItems {
		dates[e.ID] = e.CreatedAt
	}
	for _, e := range r.Comments {
		dates[e.ID] = e.CreatedAt
	}
	for _, thread := range r.ReviewThreads {
		for _, e := range thread.Comments {
			dates[e.ID] = e.CreatedAt
		}
	}
	for _, e := range r.Reviews {
		if e.State != "PENDING" {
			dates[e.ID] = e.SubmittedAt
		}
	}
	return dates
}

func (s *summary) add(r record) []string {
	dates := r.dates()
	roles := map[string]bool{}
	for _, e := range r.Evidence {
		if r.Attribution == "confirmed" && (e.Match == "name_only" || e.Match == "conflict") {
			continue
		}
		when := dates[e.ID]
		switch e.Role {
		case "authored":
			when = r.CreatedAt
		case "author", "coauthor":
			when = dates["author:"+e.SHA]
		case "committer":
			when = dates["committer:"+e.SHA]
		case "pusher":
			if e.Event != nil {
				when = e.Event.Timestamp
			}
		case "reviewed":
			if when == "" {
				continue
			}
		}
		if s.Since != "" || s.Until != "" {
			t, err := time.Parse(time.RFC3339, when)
			day := t.UTC().Format(time.DateOnly)
			if err != nil || day < s.Since || (s.Until != "" && day > s.Until) {
				continue
			}
		}
		if e.Role == "reviewed" && r.Attribution == "confirmed" {
			s.Reviews++
		}
		roles[e.Role] = true
	}
	if len(roles) == 0 {
		return nil
	}
	if len(r.Gaps) > 0 {
		s.Gaps++
	}
	if r.Attribution == "confirmed" {
		s.Confirmed[r.Kind]++
		if s.Repositories[r.Repo] == nil {
			s.Repositories[r.Repo] = map[string]int{}
		}
		s.Repositories[r.Repo][r.Kind]++
		for role := range roles {
			s.Roles[r.Kind+"."+role]++
		}
	} else {
		s.Other[r.Attribution]++
	}
	return slices.Sorted(maps.Keys(roles))
}

func markdown(text string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", "[", "\\[", "]", "\\]").Replace(strings.Join(strings.Fields(text), " "))
}

// Report reads one snapshot. It never needs Git or GitHub access.
func Report(root, out, since, until string, themes map[string][]string) error {
	for _, d := range []string{since, until} {
		if d != "" {
			if _, err := time.Parse(time.DateOnly, d); err != nil {
				return err
			}
		}
	}
	if until != "" && since > until {
		return fmt.Errorf("--since must not follow --until")
	}
	// A collection directory can also contain backups from --refresh.
	if _, err := os.Stat(filepath.Join(root, "archive", "sources.json")); err == nil {
		root = filepath.Join(root, "archive")
	} else if !os.IsNotExist(err) {
		return err
	}
	s := summary{Since: since, Until: until, Confirmed: map[string]int{}, Repositories: map[string]map[string]int{}, Roles: map[string]int{}, Other: map[string]int{}}
	groups := map[string][]string{}
	names := slices.Sorted(maps.Keys(themes))
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.Name() != "data.json" || !d.Type().IsRegular() {
			return nil
		}
		var r record
		if err := readJSON(path, &r); err != nil {
			return err
		}
		if r.Repo == "" || r.Kind == "" || r.Attribution == "" || len(r.Evidence) == 0 {
			return fmt.Errorf("invalid record: %s", path)
		}
		roles := s.add(r)
		if len(roles) == 0 {
			return nil
		}
		title := r.Title
		if title == "" {
			title, _, _ = strings.Cut(r.Message, "\n")
		}
		group := r.Repo
		if r.Attribution != "confirmed" {
			group = "Evidence: " + r.Attribution
		} else {
		search:
			for _, name := range names {
				for _, word := range themes[name] {
					if strings.Contains(strings.ToLower(title), strings.ToLower(word)) {
						group = name
						break search
					}
				}
			}
		}
		link := markdown(r.Repo + " " + r.Kind + " " + r.key())
		if strings.HasPrefix(r.URL, "https://github.com/") && !strings.ContainsAny(r.URL, " ()\r\n") {
			link = "[" + link + "](" + r.URL + ")"
		}
		groups[group] = append(groups[group], fmt.Sprintf("- %s %s (%s)\n", link, markdown(title), markdown(strings.Join(roles, ", "))))
		return nil
	})
	if err != nil {
		return err
	}
	var md strings.Builder
	fmt.Fprintf(&md, "# Contributions\n\nConfirmed: %d PRs, %d issues, %d commits, %d push-only records.\n\nSubmitted reviews: %d on %d PRs.\n", s.Confirmed["pr"], s.Confirmed["issue"], s.Confirmed["commit"], s.Confirmed["push"], s.Reviews, s.Roles["pr.reviewed"])
	if since != "" || until != "" {
		fmt.Fprintf(&md, "\nUTC activity: %s to %s. Undated evidence is excluded.\n", since, until)
	}
	for _, group := range slices.Sorted(maps.Keys(groups)) {
		fmt.Fprintf(&md, "\n## %s\n\n%s", markdown(group), strings.Join(groups[group], ""))
	}
	if err := saveJSON(filepath.Join(out, "summary.json"), s); err != nil {
		return err
	}
	return writeFile(filepath.Join(out, "report.md"), []byte(md.String()))
}
