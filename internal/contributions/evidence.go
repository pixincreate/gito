package contributions

import (
	"regexp"
	"slices"
	"strings"
)

type activity map[string][]push

var coauthor = regexp.MustCompile(`(?im)^co-authored-by:[ \t]*(.*?)[ \t]*<([^<>\n]+)>[ \t\r]*$`)

func (s source) matches(r record, pushes activity) []evidence {
	var found []evidence
	check := func(p person, role, id string) {
		if strings.EqualFold(p.Login, s.Login) {
			found = append(found, evidence{Role: role, Login: p.Login, ID: id})
		}
	}
	check(r.Author, "authored", r.ID)
	for _, a := range r.Assignees {
		check(a, "assigned", r.ID)
	}
	for _, e := range r.TimelineItems {
		switch e.Type {
		case "AssignedEvent", "UnassignedEvent":
			check(e.Assignee, "assignment_history", e.ID)
		case "IssueComment":
			check(e.Author, "commented", e.ID)
		case "PullRequestReview":
			check(e.Author, "reviewed", e.ID)
		case "ReviewRequestedEvent":
			check(e.Actor, "requested_review", e.ID)
		case "MergedEvent":
			check(e.Actor, "merged", e.ID)
		case "HeadRefForcePushedEvent":
			check(e.Actor, "force_pushed", e.ID)
		case "ClosedEvent":
			check(e.Actor, "closed", e.ID)
		case "ReopenedEvent":
			check(e.Actor, "reopened", e.ID)
		}
	}
	for _, e := range r.Comments {
		check(e.Author, "commented", e.ID)
	}
	for _, e := range r.Reviews {
		check(e.Author, "reviewed", e.ID)
	}
	for _, thread := range r.ReviewThreads {
		for _, e := range thread.Comments {
			check(e.Author, "inline_comment", e.ID)
		}
	}
	matchCommit := func(c commit) {
		matchPerson := func(p person, role string) {
			match := ""
			switch {
			case p.User != nil && strings.EqualFold(p.User.Login, s.Login):
				match = "login"
			case slices.Contains(s.Emails, strings.ToLower(p.Email)):
				match = "email"
				if p.User != nil && p.User.Login != "" {
					match = "conflict"
				}
			case slices.Contains(s.Aliases, strings.ToLower(p.Name)):
				match = "name_only"
			default:
				return
			}
			found = append(found, evidence{Role: role, Match: match, Person: &p, SHA: c.OID})
		}
		matchPerson(c.Author, "author")
		matchPerson(c.Committer, "committer")
		for _, m := range coauthor.FindAllStringSubmatch(c.Message, -1) {
			matchPerson(person{Name: m[1], Email: m[2]}, "coauthor")
		}
		for _, p := range pushes[c.OID] {
			if r.OID != "" || (strings.EqualFold(r.HeadRepository.NameWithOwner, s.Name) && p.Ref == "refs/heads/"+r.HeadRefName) {
				found = append(found, evidence{Role: "pusher", Event: &p})
			}
		}
	}
	if r.OID != "" {
		matchCommit(r.commit)
	}
	for _, row := range r.Commits {
		matchCommit(row.Commit)
	}
	return found
}
