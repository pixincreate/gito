package github

import (
	"encoding/json"
	"fmt"
	"time"
)

const (
	apiVersion = "2022-11-28"
	jsonType   = "application/vnd.github+json"
	diffType   = "application/vnd.github.diff"
)

type restClient struct {
	request func(method, endpoint, accept string, fields map[string]string) ([]byte, error)
}

type user struct{ Login string }
type named struct{ Name string }

type apiPullRequest struct {
	Number             int
	Title, Body, State string
	HTMLURL            string    `json:"html_url"`
	CreatedAt          time.Time `json:"created_at"`
	User               user
	Base, Head         Branch
	Labels             []named
	Assignees          []user
}

func (p apiPullRequest) pullRequest() PullRequest {
	pr := PullRequest{
		Number: p.Number, Title: p.Title, Body: p.Body, State: p.State,
		HTMLURL: p.HTMLURL, CreatedAt: p.CreatedAt, Author: p.User.Login,
		Base: p.Base, Head: p.Head,
		Labels: make([]string, len(p.Labels)), Assignees: make([]string, len(p.Assignees)),
	}
	for i, label := range p.Labels {
		pr.Labels[i] = label.Name
	}
	for i, assignee := range p.Assignees {
		pr.Assignees[i] = assignee.Login
	}
	return pr
}

type apiComment struct {
	User              user
	Body, Path        string
	Line              int
	DiffHunk          string    `json:"diff_hunk"`
	AuthorAssociation string    `json:"author_association"`
	HTMLURL           string    `json:"html_url"`
	CreatedAt         time.Time `json:"created_at"`
}

func (c apiComment) comment() ReviewComment {
	return ReviewComment{
		Author: c.User.Login, AuthorAssociation: c.AuthorAssociation,
		Body: c.Body, DiffHunk: c.DiffHunk, Path: c.Path, Line: c.Line,
		HTMLURL: c.HTMLURL, CreatedAt: c.CreatedAt,
	}
}

func (c restClient) jsonRequest(method, endpoint string, fields map[string]string, dst any) error {
	data, err := c.request(method, endpoint, jsonType, fields)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}
	return nil
}

func (c restClient) pr(method, endpoint string, fields map[string]string) (*PullRequest, error) {
	var data apiPullRequest
	if err := c.jsonRequest(method, endpoint, fields, &data); err != nil {
		return nil, err
	}
	pr := data.pullRequest()
	return &pr, nil
}

func (c restClient) CreatePullRequest(repo string, pr PullRequest) (*PullRequest, error) {
	return c.pr("POST", "/repos/"+repo+"/pulls", map[string]string{
		"title": pr.Title, "body": pr.Body, "base": pr.Base.Ref, "head": pr.Head.Ref,
	})
}

func (c restClient) ListPullRequests(repo, state string, limit int) ([]PullRequest, error) {
	endpoint := fmt.Sprintf("/repos/%s/pulls?state=%s&per_page=%d", repo, state, limit)
	var data []apiPullRequest
	if err := c.jsonRequest("GET", endpoint, nil, &data); err != nil {
		return nil, err
	}
	prs := make([]PullRequest, len(data))
	for i, p := range data {
		prs[i] = p.pullRequest()
	}
	return prs, nil
}

func pullPath(repo, number string) string {
	return "/repos/" + repo + "/pulls/" + number
}

func (c restClient) GetPullRequest(repo, number string) (*PullRequest, error) {
	return c.pr("GET", pullPath(repo, number), nil)
}

func (c restClient) MergePullRequest(repo, number, method string, deleteBranch bool) (*PullRequest, error) {
	pr, err := c.GetPullRequest(repo, number)
	if err != nil {
		return nil, err
	}
	_, err = c.request("PUT", pullPath(repo, number)+"/merge", jsonType, map[string]string{"merge_method": method})
	if err != nil {
		return nil, err
	}
	if deleteBranch && pr.Head.Ref != "" {
		_, err = c.request("DELETE", "/repos/"+repo+"/git/refs/heads/"+pr.Head.Ref, jsonType, nil)
		if err != nil {
			return nil, err
		}
	}
	pr.State = "closed"
	return pr, nil
}

func (c restClient) ClosePullRequest(repo, number string) (*PullRequest, error) {
	return c.pr("PATCH", pullPath(repo, number), map[string]string{"state": "closed"})
}

func (c restClient) GetPullRequestComments(repo, number string) ([]ReviewComment, error) {
	var data []apiComment
	if err := c.jsonRequest("GET", pullPath(repo, number)+"/comments", nil, &data); err != nil {
		return nil, err
	}
	var comments []ReviewComment
	for _, row := range data {
		comments = append(comments, row.comment())
	}
	return comments, nil
}

func (c restClient) ReplyToPullRequestComment(repo, number, id, body string) (*ReviewComment, error) {
	endpoint := pullPath(repo, number) + "/comments/" + id + "/replies"
	var data apiComment
	if err := c.jsonRequest("POST", endpoint, map[string]string{"body": body}, &data); err != nil {
		return nil, err
	}
	comment := data.comment()
	return &comment, nil
}

func (c restClient) GetPullRequestDiff(repo, number string) (string, error) {
	out, err := c.request("GET", pullPath(repo, number), diffType, nil)
	return string(out), err
}

func (c restClient) GetPullRequestReviewers(repo, number string) ([]string, error) {
	var data struct {
		Users []user
		Teams []named
	}
	if err := c.jsonRequest("GET", pullPath(repo, number)+"/requested_reviewers", nil, &data); err != nil {
		return nil, err
	}
	result := make([]string, 0, len(data.Users)+len(data.Teams))
	for _, reviewer := range data.Users {
		result = append(result, reviewer.Login)
	}
	for _, team := range data.Teams {
		result = append(result, team.Name)
	}
	return result, nil
}
