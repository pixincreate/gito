package contributions

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
)

// Keep the GitHub fields intact. Decode only the fields needed for attribution and reports.
type document map[string]json.RawMessage

type person struct {
	Name  string  `json:"name,omitempty"`
	Email string  `json:"email,omitempty"`
	Login string  `json:"login,omitempty"`
	User  *person `json:"user,omitempty"`
}

type progress struct {
	Scanned, Expected, Linked int
	Cursor                    string
	Done                      bool
	Saved                     []string
	Gaps                      []string
}

func (s source) save(dir, kind, key string, data document, matches []evidence, gaps []string) error {
	attribution := "uncertain"
	if slices.ContainsFunc(matches, func(e evidence) bool { return e.Match != "name_only" && e.Match != "conflict" }) {
		attribution = "confirmed"
	}
	metadata := struct {
		Repo        string     `json:"repo"`
		Kind        string     `json:"kind"`
		Attribution string     `json:"attribution"`
		Evidence    []evidence `json:"evidence"`
		Gaps        []string   `json:"gaps,omitempty"`
	}{s.Name, kind, attribution, matches, gaps}
	encoded, err := json.Marshal(metadata)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(encoded, &data); err != nil {
		return err
	}
	return saveJSON(filepath.Join(dir, kind, key, "data.json"), data)
}

type push struct {
	Actor     string `json:"actor"`
	ID        int64  `json:"id"`
	Ref       string `json:"ref"`
	Timestamp string `json:"timestamp"`
	Before    string `json:"before"`
	After     string `json:"after"`
	Type      string `json:"activity_type"`
}

type evidence struct {
	Role   string  `json:"role"`
	ID     string  `json:"id,omitempty"`
	Login  string  `json:"login,omitempty"`
	Match  string  `json:"match,omitempty"`
	SHA    string  `json:"sha,omitempty"`
	Person *person `json:"person,omitempty"`
	Event  *push   `json:"event,omitempty"`
}

type event struct {
	Type                              string `json:"__typename"`
	ID, CreatedAt, SubmittedAt, State string
	Author, Actor, Assignee           person
}

type commit struct {
	OID           string `json:"oid"`
	Message       string `json:"message"`
	Author        person `json:"author"`
	Committer     person `json:"committer"`
	AuthoredDate  string `json:"authoredDate"`
	CommittedDate string `json:"committedDate"`
}

type record struct {
	commit
	ID, Kind, Repo, URL, Title, CreatedAt, Attribution string
	Number                                             int
	ChangedFiles                                       int
	Files                                              []json.RawMessage
	Assignees                                          []person
	Comments, TimelineItems, Reviews                   []event
	ReviewThreads                                      []struct{ Comments []event }
	Commits                                            []struct{ Commit commit }
	HeadRepository                                     struct{ NameWithOwner string }
	HeadRefName                                        string
	Evidence                                           []evidence
	Gaps                                               []string
}

func (r record) key() string {
	if r.OID != "" {
		return r.OID
	}
	return strconv.Itoa(r.Number)
}

func readJSON[T any](path string, dst *T) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err = json.Unmarshal(data, dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

func saveJSON[T any](path string, value T) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return writeFile(path, append(data, '\n'))
}

func writeFile(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, ".gito-*")
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if err = errors.Join(err, f.Close()); err == nil {
		err = os.Rename(f.Name(), path)
	}
	if err != nil {
		return errors.Join(err, os.Remove(f.Name()))
	}
	return nil
}
