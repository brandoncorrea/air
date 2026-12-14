package status_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/status"
)

func TestAnswersThatAirIsUp(t *testing.T) {
	answer := get(t, aCommit, "/health")

	require.Equal(t, http.StatusOK, answer.Code)
	require.Equal(t, "application/json", answer.Header().Get("Content-Type"))
	require.JSONEq(t, `{"status":"up"}`, answer.Body.String())
}

func TestAnswersTheCommitAirWasBuiltFrom(t *testing.T) {
	answer := get(t, aCommit, "/version")

	require.Equal(t, http.StatusOK, answer.Code)
	require.Equal(t, "application/json", answer.Header().Get("Content-Type"))
	require.JSONEq(t, `{"commit":"`+aCommit+`"}`, answer.Body.String())
}

func TestAnswersUnknownForAnythingButAFullCommitID(t *testing.T) {
	for name, commit := range map[string]string{
		"an unset commit":                      "",
		"a binding the deploy didn't resolve":  "${_self.COMMIT_HASH}",
		"a short commit ID":                    aCommit[:7],
		"a commit ID in capitals":              strings.ToUpper(aCommit),
		"a longer ID, like a SHA-256 commit's": strings.Repeat("a", 64),
	} {
		t.Run(name, func(t *testing.T) {
			answer := get(t, commit, "/version")

			require.JSONEq(t, `{"commit":"unknown"}`, answer.Body.String())
		})
	}
}

func TestAnswersNotFoundOnAnyOtherPath(t *testing.T) {
	for name, path := range map[string]string{
		"an airspace route":    "/airspace",
		"a path below /health": "/health/sources",
	} {
		t.Run(name, func(t *testing.T) {
			answer := get(t, aCommit, path)

			require.Equal(t, http.StatusNotFound, answer.Code)
		})
	}
}

// aCommit is a full commit ID, as git writes one: air-tq7.3's.
const aCommit = "4348e53701be90189deb3513e655b2d126aa6c5c"

// get answers a GET for path from a mux with only status's routes, told air was built
// from commit.
func get(t *testing.T, commit, path string) *httptest.ResponseRecorder {
	t.Helper()
	mux := http.NewServeMux()
	status.Register(mux, commit)
	answer := httptest.NewRecorder()
	mux.ServeHTTP(answer, httptest.NewRequest(http.MethodGet, path, nil))
	return answer
}
