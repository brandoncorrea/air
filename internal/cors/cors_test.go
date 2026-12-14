package cors_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/cors"
)

func TestLetsAPageAtAnAllowedOriginReadTheAnswer(t *testing.T) {
	answer := send(allowing(t, "https://air.bwawan.com"), get("https://air.bwawan.com"))

	require.Equal(t, theAnswer, answer.Body.String())
	require.Equal(t, "https://air.bwawan.com", answer.Header().Get("Access-Control-Allow-Origin"))
	require.Equal(t, "Origin", answer.Header().Get("Vary"))
}

func TestAllowsEachOriginInTheList(t *testing.T) {
	handler := allowing(t, "https://air.bwawan.com, http://localhost:5173")

	for _, origin := range []string{"https://air.bwawan.com", "http://localhost:5173"} {
		answer := send(handler, get(origin))

		require.Equal(t, origin, answer.Header().Get("Access-Control-Allow-Origin"))
	}
}

func TestDoesNotLetAPageAtAnotherOriginReadTheAnswer(t *testing.T) {
	answer := send(allowing(t, "https://air.bwawan.com"), get("https://example.com"))

	require.Empty(t, answer.Header().Get("Access-Control-Allow-Origin"))
	require.Equal(t, "Origin", answer.Header().Get("Vary"),
		"a cache must not serve this answer to a page at an allowed origin")
}

func TestLetsNoPageReadTheAnswerByDefault(t *testing.T) {
	answer := send(allowing(t, ""), get("https://air.bwawan.com"))

	require.Empty(t, answer.Header().Get("Access-Control-Allow-Origin"))
}

func TestAnswersAPreflightFromAnAllowedOrigin(t *testing.T) {
	answer := send(allowing(t, "https://air.bwawan.com"),
		preflight("https://air.bwawan.com", http.MethodGet, "/health"))

	require.Equal(t, http.StatusNoContent, answer.Code)
	require.Equal(t, "https://air.bwawan.com", answer.Header().Get("Access-Control-Allow-Origin"))
	require.Empty(t, answer.Body.String(), "a preflight must not reach the handler")
}

func TestAllowsAPreflightFromAnotherOriginNothing(t *testing.T) {
	answer := send(allowing(t, "https://air.bwawan.com"),
		preflight("https://example.com", http.MethodGet, "/health"))

	require.Empty(t, answer.Header().Get("Access-Control-Allow-Origin"))
}

func TestAnswersNotFoundToAPreflightForAPathAirDoesNotServe(t *testing.T) {
	answer := send(allowing(t, "https://air.bwawan.com"),
		preflight("https://air.bwawan.com", http.MethodGet, "/airspace"))

	require.Equal(t, http.StatusNotFound, answer.Code)
}

func TestRefusesAPreflightForAMethodAirDoesNotServe(t *testing.T) {
	answer := send(allowing(t, "https://air.bwawan.com"),
		preflight("https://air.bwawan.com", http.MethodDelete, "/health"))

	require.Equal(t, http.StatusMethodNotAllowed, answer.Code)
}

func TestAnswersAGETThatNamesAMethodAsAPreflightWould(t *testing.T) {
	request := get("https://air.bwawan.com")
	request.Header.Set("Access-Control-Request-Method", http.MethodGet)

	answer := send(allowing(t, "https://air.bwawan.com"), request)

	require.Equal(t, theAnswer, answer.Body.String())
}

func TestRefusesAnythingButAnOrigin(t *testing.T) {
	for name, origin := range map[string]string{
		"a wildcard":                        "https://*.bwawan.com",
		"a path":                            "https://air.bwawan.com/",
		"a scheme other than http or https": "ftp://air.bwawan.com",
		"no host":                           "https://",
		"capitals, which no browser sends":  "https://AIR.bwawan.com",
		"what isn't a URL":                  "https://air.bwawan.com:http",
	} {
		t.Run(name, func(t *testing.T) {
			_, err := cors.ParseOrigins(origin)

			require.EqualError(t, err, fmt.Sprintf("%q is not an origin, like https://example.com", origin))
		})
	}
}

func TestRefusesEveryEntryThatIsNotAnOrigin(t *testing.T) {
	_, err := cors.ParseOrigins("* https://air.bwawan.com ftp://air.bwawan.com")

	require.EqualError(t, err, `"*" is not an origin, like https://example.com`+"\n"+
		`"ftp://air.bwawan.com" is not an origin, like https://example.com`)
}

// theAnswer is what the route behind cors answers.
const theAnswer = "the answer"

// allowing returns routes with one, GET /health, which answers theAnswer, allowing the
// origins in list.
func allowing(t *testing.T, list string) http.Handler {
	t.Helper()
	origins, err := cors.ParseOrigins(list)
	require.NoError(t, err)
	routes := http.NewServeMux()
	routes.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.Write([]byte(theAnswer))
	})
	return origins.Allow(routes)
}

// get returns a GET that a page at origin sends.
func get(origin string) *http.Request {
	request := httptest.NewRequest(http.MethodGet, "/health", nil)
	request.Header.Set("Origin", origin)
	return request
}

// preflight returns the preflight a browser sends before a page at origin may send a
// request with method to path, one the CORS protocol doesn't safelist.
func preflight(origin, method, path string) *http.Request {
	request := httptest.NewRequest(http.MethodOptions, path, nil)
	request.Header.Set("Origin", origin)
	request.Header.Set("Access-Control-Request-Method", method)
	return request
}

// send answers request with handler.
func send(handler http.Handler, request *http.Request) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	handler.ServeHTTP(answer, request)
	return answer
}
