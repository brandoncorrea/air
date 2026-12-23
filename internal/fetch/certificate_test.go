package fetch_test

import (
	"crypto/tls"
	"errors"
	"log/slog"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/require"

	"bwawan.com/air/internal/fetch"
)

func TestFailsOnACertificateNobodyTrusted(t *testing.T) {
	server := httptest.NewTestServer(t, unreachable(t))
	server.Config.ErrorLog = slog.NewLogLogger(slog.DiscardHandler, slog.LevelError)
	server.StartTLS()
	client := newClient(t, fetch.Config{BaseURL: server.URL})

	_, err := getBody(t, client, fetch.Request{})

	_, isBadCertificate := errors.AsType[*tls.CertificateVerificationError](err)
	require.True(t, isBadCertificate, "%v", err)
}
