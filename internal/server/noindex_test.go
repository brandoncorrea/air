package server_test

import (
	"bufio"
	"net/http"
	"testing"
	"testing/synctest"

	"github.com/stretchr/testify/require"
)

func TestTellsSearchEnginesNotToIndexAnyAnswer(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		r := start(t, config()) // a mux with no routes, so even a 404
		conn := r.dial()
		send(t, conn, aRequest)

		response, err := http.ReadResponse(bufio.NewReader(conn), nil)
		require.NoError(t, err)
		r.finish(t)

		require.Equal(t, http.StatusNotFound, response.StatusCode)
		require.Equal(t, "noindex", response.Header.Get("X-Robots-Tag"))
	})
}
