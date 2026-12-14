// Package status tells a client whether air is up, and which commit it was built from.
// It says nothing about airspace.
package status

import (
	"encoding/json/v2"
	"net/http"
	"regexp"
)

// unknownCommit is what GET /version answers when air can't vouch for the commit it was
// told it was built from.
const unknownCommit = "unknown"

// fullCommitID matches the full ID of a commit, as git writes one.
var fullCommitID = regexp.MustCompile(`^[0-9a-f]{40}$`)

// health is what GET /health answers: that air is up. No source is loaded, so nothing in
// it may read as if one were.
type health struct {
	Status string `json:"status"`
}

// version is what GET /version answers.
type version struct {
	Commit string `json:"commit"`
}

// Register adds status's routes to mux. commit is the commit air was built from, as the
// deploy tells it.
func Register(mux *http.ServeMux, commit string) {
	mux.Handle("GET /health", answerJSON(health{Status: "up"}))
	mux.Handle("GET /version", answerJSON(version{Commit: vouchedFor(commit)}))
}

// vouchedFor returns commit if it is a full commit ID, and unknownCommit if not: unset,
// say, or a binding the deploy didn't resolve.
func vouchedFor(commit string) string {
	if !fullCommitID.MatchString(commit) {
		return unknownCommit
	}
	return commit
}

// answerJSON returns a handler that answers body, as JSON.
func answerJSON(body any) http.Handler {
	data, err := json.Marshal(body)
	if err != nil {
		panic(err) // a struct of valid UTF-8 strings always marshals
	}
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	})
}
