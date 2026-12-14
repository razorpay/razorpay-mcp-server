package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestReadmeRemoteSetupIsSafe guards ISS-3990622 (STRIX-40598). The README
// setup for the hosted server must pin mcp-remote, because npx otherwise runs
// whatever version npm serves that day, and must never put a Razorpay key or
// secret on the client's command line, where other processes can read it.
func TestReadmeRemoteSetupIsSafe(t *testing.T) {
	raw, err := os.ReadFile("../../README.md")
	require.NoError(t, err)
	readme := string(raw)

	t.Run("every mcp-remote argument is pinned", func(t *testing.T) {
		args := regexp.MustCompile(`"mcp-remote[^"]*"`).
			FindAllString(readme, -1)
		require.NotEmpty(t, args, "README should show the mcp-remote setup")

		pinned := regexp.MustCompile(`^"mcp-remote@\d+\.\d+\.\d+"$`)
		for _, arg := range args {
			assert.Regexp(t, pinned, arg,
				"mcp-remote must be pinned to an exact version")
		}
	})

	t.Run("no credentials in client configuration", func(t *testing.T) {
		for _, banned := range []string{
			"--header",
			"Authorization:",
			"| base64",
		} {
			assert.False(t, strings.Contains(readme, banned),
				"README must not contain %q", banned)
		}
	})
}
