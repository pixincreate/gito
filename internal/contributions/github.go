package contributions

import (
	"context"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/pixincreate/gito/internal/github"
)

func graph[T any](ctx context.Context, fields string, dst *T) error {
	data, err := github.API(ctx, "--hostname", "github.com", "graphql", "-f", "query={rateLimit{remaining resetAt} "+fields+"}")
	if err != nil {
		return err
	}
	var response struct {
		Data   json.RawMessage
		Errors []struct{ Message string }
	}
	if err := json.Unmarshal(data, &response); err != nil {
		return err
	}
	if len(response.Errors) > 0 {
		return fmt.Errorf("GitHub: %s", response.Errors[0].Message)
	}
	var quota struct {
		RateLimit struct {
			Remaining int
			ResetAt   string
		}
	}
	if err := json.Unmarshal(response.Data, &quota); err != nil {
		return err
	}
	if quota.RateLimit.Remaining < 25 {
		return fmt.Errorf("low GitHub quota; resume after %s", quota.RateLimit.ResetAt)
	}
	return json.Unmarshal(response.Data, dst)
}

func (s source) query(ctx context.Context, fields string) (document, error) {
	owner, name, _ := strings.Cut(s.Name, "/")
	var result struct{ Repository document }
	err := graph(ctx, fmt.Sprintf("repository(owner:%q,name:%q){%s}", owner, name, fields), &result)
	if err == nil && result.Repository == nil {
		err = fmt.Errorf("cannot read %s", s.Name)
	}
	return result.Repository, err
}

func (s source) activityPath() string {
	return "repos/" + s.Name + "/activity?actor=" + s.Login + "&per_page="
}

func (s *source) check(ctx context.Context, sample bool) error {
	if _, err := fmt.Println("Checking", s.Name); err != nil {
		return err
	}
	if _, err := s.git(ctx, "", "ls-remote", "--", s.URL, "HEAD"); err != nil {
		return err
	}
	if !s.GitHub {
		return nil
	}
	owner, name, _ := strings.Cut(s.Name, "/")
	var info struct {
		Viewer person
		User   struct {
			Login      string
			DatabaseID int64
		}
		Repository struct {
			ID, NameWithOwner    string
			PullRequests, Issues struct {
				TotalCount int
				Nodes      []struct{ Number int }
			}
		}
	}
	query := fmt.Sprintf(`viewer{login} user(login:%q){login databaseId}
	repository(owner:%q,name:%q){id nameWithOwner
	pullRequests(first:1){totalCount nodes{number projectItems(first:1){totalCount}}}
	issues(first:1){totalCount nodes{number projectItems(first:1){totalCount}}}}`, s.Login, owner, name)
	if err := graph(ctx, query, &info); err != nil {
		return err
	}
	repo := info.Repository
	if !strings.EqualFold(info.User.Login, s.Login) || info.User.DatabaseID == 0 || !strings.EqualFold(repo.NameWithOwner, s.Name) {
		return fmt.Errorf("check GitHub account %q and repository %q", s.Login, s.Name)
	}
	s.Viewer = info.Viewer.Login
	s.RepoID = repo.ID
	s.Emails = normalized(append(s.Emails, fmt.Sprintf("%d+%s@users.noreply.github.com", info.User.DatabaseID, s.Login)))
	if _, err := github.API(ctx, "--hostname", "github.com", s.activityPath()+"1"); err != nil {
		return err
	}
	if _, err := fmt.Printf("%s as %s: %d PRs, %d issues\n", s.Name, s.Viewer, repo.PullRequests.TotalCount, repo.Issues.TotalCount); err != nil {
		return err
	}
	if sample {
		for _, kind := range []string{"pr", "issue"} {
			nodes := repo.PullRequests.Nodes
			if kind == "issue" {
				nodes = repo.Issues.Nodes
			}
			if len(nodes) > 0 {
				items, err := s.details(ctx, kind, []int{nodes[0].Number})
				if err != nil {
					return err
				}
				if _, err := fmt.Println("Sample:", items[0].URL, "gaps:", items[0].Gaps); err != nil {
					return err
				}
			}
		}
	}
	return nil
}

var shaPattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func (s source) pushes(ctx context.Context) (activity, error) {
	data, err := github.API(ctx, "--hostname", "github.com", s.activityPath()+"100", "--paginate", "--slurp")
	if err != nil {
		return nil, err
	}
	var pages [][]struct {
		push
		Actor person `json:"actor"`
	}
	if err := json.Unmarshal(data, &pages); err != nil {
		return nil, err
	}
	result := activity{}
	for _, page := range pages {
		for _, row := range page {
			p := row.push
			if !strings.EqualFold(row.Actor.Login, s.Login) || (p.Type != "push" && p.Type != "force_push") {
				continue
			}
			if !shaPattern.MatchString(p.After) {
				return nil, fmt.Errorf("invalid push target for event %d", p.ID)
			}
			p.Actor = row.Actor.Login
			result[p.After] = append(result[p.After], p)
		}
	}
	return result, nil
}
