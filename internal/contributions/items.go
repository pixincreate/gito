package contributions

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
)

type connection struct {
	name         string
	size         int
	fields, args string
}

func (s source) scanPage(ctx context.Context, dir, kind string, pushes activity, stats *progress) error {
	name := "issues"
	if kind == "pr" {
		name = "pullRequests"
	}
	fields, conns := schema(kind, false)
	list := connection{name, 60, fields, ",orderBy:{field:CREATED_AT,direction:DESC}"}
	data, err := s.query(ctx, list.query(stats.Cursor))
	if err != nil {
		return err
	}
	var p page
	if err = json.Unmarshal(data[name], &p); err != nil {
		return err
	}
	if p.PageInfo.HasNextPage && (p.PageInfo.EndCursor == "" || p.PageInfo.EndCursor == stats.Cursor) {
		return fmt.Errorf("invalid %s cursor", name)
	}
	if stats.Scanned == 0 {
		stats.Expected = p.TotalCount
	}
	var candidates []int
	discovered := map[int][]evidence{}
	for _, node := range p.Nodes {
		r, err := parseItem(ctx, kind, node, conns)
		if err != nil {
			return err
		}
		matches := s.matches(r.record, pushes)
		if len(matches) > 0 || len(r.Gaps) > 0 {
			discovered[r.Number] = matches
			candidates = append(candidates, r.Number)
		}
	}
	for batch := range slices.Chunk(candidates, 6) {
		items, err := s.details(ctx, kind, batch)
		if err != nil {
			return err
		}
		for _, r := range items {
			matches := s.matches(r.record, pushes)
			if len(matches) == 0 && len(discovered[r.Number]) > 0 {
				matches = discovered[r.Number]
				r.Gaps = append(r.Gaps, "Evidence visible only during discovery")
			}
			if len(r.Gaps) > 0 {
				stats.Gaps = append(stats.Gaps, fmt.Sprintf("#%d: %v", r.Number, r.Gaps))
			}
			if len(matches) > 0 {
				if err := s.save(dir, kind, r.key(), r.raw, matches, r.Gaps); err != nil {
					return err
				}
				stats.Saved = append(stats.Saved, r.key())
			}
		}
	}
	stats.Scanned += len(p.Nodes)
	stats.Cursor = p.PageInfo.EndCursor
	stats.Done = !p.PageInfo.HasNextPage
	_, err = fmt.Printf("%s %s: %d/%d scanned, %d saved\n", s.Name, kind, stats.Scanned, stats.Expected, len(stats.Saved))
	return err
}

func (c connection) query(cursor string) string {
	count := "totalCount"
	if c.name == "timelineItems" {
		count = "totalCount:filteredCount"
	}
	after := ""
	if cursor != "" {
		after = fmt.Sprintf(",after:%q", cursor)
	}
	return fmt.Sprintf("%s(first:%d%s%s){%s pageInfo{hasNextPage endCursor} nodes{%s}}", c.name, c.size, after, c.args, count, c.fields)
}

const reference = "id url number title state repository{nameWithOwner}"
const inline = "id author{login} body url createdAt updatedAt path line originalLine diffHunk replyTo{id} pullRequestReview{id}"

// Discovery checks all items, not just items returned by a user search.
func schema(kind string, full bool) (string, []connection) {
	fields := "id number author{login}"
	conns := []connection{{"assignees", 10, "login", ""}}
	types := "ASSIGNED_EVENT UNASSIGNED_EVENT CLOSED_EVENT REOPENED_EVENT"
	events := `__typename
	...on AssignedEvent{id createdAt actor{login} assignee{...on User{login}}}
	...on UnassignedEvent{id createdAt actor{login} assignee{...on User{login}}}
	...on ClosedEvent{id createdAt actor{login} closer{...on PullRequest{number url title state} ...on Commit{oid url}}}
	...on ReopenedEvent{id createdAt actor{login}}`
	if full {
		fields += " title url body state createdAt updatedAt closedAt milestone{title url dueOn}"
		conns = append(conns, connection{"labels", 25, "name description", ""},
			connection{"participants", 50, "login", ""},
			connection{"projectItems", 10, "id isArchived project{number title url}", ",includeArchived:true"},
			connection{"comments", 50, "id author{login} body url createdAt updatedAt", ""})
		types += " CROSS_REFERENCED_EVENT CONNECTED_EVENT DISCONNECTED_EVENT"
		for _, event := range []string{"CrossReferencedEvent", "ConnectedEvent", "DisconnectedEvent"} {
			events += " ...on " + event + "{id createdAt actor{login} source{__typename ...on PullRequest{" + reference + "} ...on Issue{" + reference + "}}}"
		}
	} else {
		types += " ISSUE_COMMENT"
		events += " ...on IssueComment{id author{login}}"
	}
	if kind == "pr" {
		fields += " headRefName headRepository{nameWithOwner} headRefOid"
		types += " REVIEW_REQUESTED_EVENT HEAD_REF_FORCE_PUSHED_EVENT MERGED_EVENT"
		events += ` ...on ReviewRequestedEvent{id createdAt actor{login} requestedReviewer{__typename ...on User{login} ...on Team{slug}}}
		...on HeadRefForcePushedEvent{id createdAt actor{login} beforeCommit{oid} afterCommit{oid}}
		...on MergedEvent{id createdAt actor{login} commit{oid}}`
		commitFields := "oid message author{name email user{login}} committer{name email user{login}}"
		comments := connection{"comments", 3, "id author{login}", ""}
		thread := "id "
		nCommits, nThreads := 10, 4
		if full {
			fields += " baseRefName isDraft mergedAt mergedBy{login} mergeCommit{oid} additions deletions changedFiles"
			commitFields += " url committedDate authoredDate"
			nCommits, nThreads = 30, 20
			comments = connection{"comments", 10, inline, ""}
			thread += "path line isResolved isOutdated resolvedBy{login} "
			conns = append(conns, connection{"files", 100, "path additions deletions changeType", ""},
				connection{"closingIssuesReferences", 20, reference, ""},
				connection{"reviews", 50, "id author{login} state body url submittedAt createdAt", ""})
		} else {
			types += " PULL_REQUEST_REVIEW"
			events += " ...on PullRequestReview{id author{login}}"
		}
		conns = append(conns, connection{"commits", nCommits, "commit{" + commitFields + "}", ""},
			connection{"reviewThreads", nThreads, thread + comments.query(""), ""})
	} else if full {
		conns = append(conns, connection{"closedByPullRequestsReferences", 20, reference, ",includeClosedPrs:true"})
	}
	conns = append(conns, connection{"timelineItems", 50, events, ",itemTypes:[" + types + "]"})
	for _, c := range conns {
		fields += " " + c.query("")
	}
	return fields, conns
}

type page struct {
	TotalCount int
	PageInfo   struct {
		HasNextPage bool
		EndCursor   string
	}
	Nodes []document
}

// Each connection has its own cursor, including the comments in each review thread.
func expand(ctx context.Context, node document, typ string, conns []connection, gaps *[]string) error {
	for _, c := range conns {
		var p page
		if err := json.Unmarshal(node[c.name], &p); err != nil {
			return err
		}
		expected := p.TotalCount
		rows := []document{}
		for {
			for _, row := range p.Nodes {
				if row == nil {
					continue
				}
				if c.name == "reviewThreads" {
					fields := "id author{login}"
					if row["isResolved"] != nil {
						fields = inline
					}
					if err := expand(ctx, row, "PullRequestReviewThread", []connection{{"comments", 100, fields, ""}}, gaps); err != nil {
						return err
					}
				}
				rows = append(rows, row)
			}
			if !p.PageInfo.HasNextPage {
				break
			}
			cursor := p.PageInfo.EndCursor
			if cursor == "" {
				return fmt.Errorf("missing cursor for %s", c.name)
			}
			c.size = 100
			var next struct{ Node document }
			query := fmt.Sprintf("node(id:%s){...on %s{%s}}", node["id"], typ, c.query(cursor))
			if err := graph(ctx, query, &next); err != nil {
				return err
			}
			p = page{}
			if err := json.Unmarshal(next.Node[c.name], &p); err != nil {
				return err
			}
			if p.PageInfo.HasNextPage && cursor == p.PageInfo.EndCursor {
				return fmt.Errorf("repeated cursor for %s", c.name)
			}
		}
		if string(node[c.name]) == "null" || expected != len(rows) {
			*gaps = append(*gaps, fmt.Sprintf("%s: %d visible of %d", c.name, len(rows), expected))
		}
		data, err := json.Marshal(rows)
		if err != nil {
			return err
		}
		node[c.name] = data
	}
	return nil
}

type item struct {
	record
	raw document
}

func parseItem(ctx context.Context, kind string, node document, conns []connection) (item, error) {
	typ := "Issue"
	if kind == "pr" {
		typ = "PullRequest"
	}
	result := item{raw: node}
	if err := expand(ctx, node, typ, conns, &result.Gaps); err != nil {
		return result, err
	}
	data, err := json.Marshal(node)
	if err != nil {
		return result, err
	}
	if err := json.Unmarshal(data, &result.record); err != nil {
		return result, err
	}
	if result.Number <= 0 {
		return result, fmt.Errorf("invalid %s number", kind)
	}
	if kind == "pr" && node["files"] != nil && result.ChangedFiles != len(result.Files) {
		result.Gaps = append(result.Gaps, "File count differs from changedFiles")
	}
	return result, nil
}

func (s source) details(ctx context.Context, kind string, numbers []int) ([]item, error) {
	name := "issue"
	if kind == "pr" {
		name = "pullRequest"
	}
	fields, conns := schema(kind, true)
	var query strings.Builder
	for i, n := range numbers {
		fmt.Fprintf(&query, "n%d:%s(number:%d){%s} ", i, name, n, fields)
	}
	response, err := s.query(ctx, query.String())
	if err != nil {
		return nil, err
	}
	var items []item
	for i, n := range numbers {
		var node document
		if err := json.Unmarshal(response[fmt.Sprintf("n%d", i)], &node); err != nil {
			return nil, err
		}
		entry, err := parseItem(ctx, kind, node, conns)
		if err != nil {
			return nil, err
		}
		if entry.Number != n {
			return nil, fmt.Errorf("unexpected %s for #%d", kind, n)
		}
		items = append(items, entry)
	}
	return items, nil
}
