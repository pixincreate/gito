// Package contributions collects Git and GitHub activity and reports on saved archives.
package contributions

import (
	"fmt"
	"maps"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/pixincreate/gito/internal/config"
)

// Config specifies the contributor, sources, output directory, and report themes.
type Config struct {
	Username, Login, Owner, Out string
	Repos, Emails, Aliases      []string
	Git                         map[string]GitRepo
	Themes                      map[string][]string
}

// GitRepo specifies a Git-only source and its commit email addresses.
type GitRepo struct {
	URL    string
	Emails []string
}

type source struct {
	Name, URL, Login string
	Emails, Aliases  []string
	GitHub           bool
	Viewer, RepoID   string
}

var loginPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

func normalized(values []string) []string {
	var result []string
	for _, v := range values {
		if v = strings.ToLower(strings.TrimSpace(v)); v != "" {
			result = append(result, v)
		}
	}
	slices.Sort(result)
	return slices.Compact(result)
}

func (cfg Config) sources() ([]source, error) {
	if cfg.Username == "" {
		cfg.Username = cfg.Login
	}
	login := strings.ToLower(strings.TrimSpace(cfg.Username))
	if !loginPattern.MatchString(login) {
		return nil, fmt.Errorf("enter a valid username")
	}
	var sources []source
	if cfg.Git == nil {
		cfg.Git = map[string]GitRepo{}
	}
	for _, name := range cfg.Repos {
		name = strings.TrimSpace(name)
		if strings.HasPrefix(name, "ssh://") {
			key := strings.TrimSuffix(path.Base(name), ".git")
			if _, exists := cfg.Git[key]; exists {
				return nil, fmt.Errorf("duplicate Git repository %s", key)
			}
			cfg.Git[key] = GitRepo{URL: name}
			continue
		}
		if !strings.Contains(name, "/") {
			name = cfg.Owner + "/" + name
		}
		name = strings.ToLower(strings.TrimSpace(name))
		sources = append(sources, source{Name: name, URL: "https://github.com/" + name + ".git", GitHub: true})
	}
	for _, key := range slices.Sorted(maps.Keys(cfg.Git)) {
		g := cfg.Git[key]
		u, err := url.Parse(g.URL)
		if err != nil || u.Scheme != "ssh" || u.Hostname() == "" || u.Path == "" || u.RawQuery != "" || u.Fragment != "" {
			return nil, fmt.Errorf("use ssh://user@host/path.git for %s", key)
		}
		if _, ok := u.User.Password(); ok {
			return nil, fmt.Errorf("do not include passwords in Git URLs")
		}
		sources = append(sources, source{Name: "git/" + strings.ToLower(key), URL: g.URL, Emails: g.Emails})
	}
	if len(sources) == 0 {
		return nil, fmt.Errorf("specify at least one repository")
	}
	seen := map[string]bool{}
	for i := range sources {
		s := &sources[i]
		if !config.ValidRepo(s.Name) || seen[s.Name] {
			return nil, fmt.Errorf("invalid or duplicate repository %q; use owner/name", s.Name)
		}
		seen[s.Name] = true
		s.Login = login
		s.Aliases = normalized(append(cfg.Aliases, login))
		s.Emails = normalized(append(append(s.Emails, cfg.Emails...), login+"@users.noreply.github.com"))
		for _, email := range s.Emails {
			if !strings.Contains(email, "@") {
				return nil, fmt.Errorf("invalid commit email for %s", s.Name)
			}
		}
	}
	return sources, nil
}
