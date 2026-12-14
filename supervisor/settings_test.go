package supervisor_test

import (
	"encoding/json/v2"
	"os"
	"testing"

	"github.com/stretchr/testify/require"
)

// A background session takes its environment from the claude daemon, not from the command
// that starts it, so only the settings of the directory it runs in reach every one.
func TestSessionsInTheCheckoutRunWithTheRetryWatchdog(t *testing.T) {
	t.Parallel()
	data, err := os.ReadFile("../.claude/settings.json")
	require.NoError(t, err)
	var settings struct {
		Env map[string]string `json:"env"`
	}

	require.NoError(t, json.Unmarshal(data, &settings))

	require.Equal(t, "1", settings.Env["CLAUDE_CODE_RETRY_WATCHDOG"])
}
