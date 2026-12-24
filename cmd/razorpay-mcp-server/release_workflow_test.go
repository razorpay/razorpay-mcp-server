package main

import (
	"os"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/yaml.v3"
)

type workflowStep struct {
	Uses string            `yaml:"uses"`
	With map[string]string `yaml:"with"`
}

type workflow struct {
	Jobs map[string]struct {
		Steps []workflowStep `yaml:"steps"`
	} `yaml:"jobs"`
}

// TestReleaseVerifiesGoReleaser guards ISS-3990621 (STRIX-40596). The release
// job runs the GoReleaser binary with permission to publish releases, so it
// must run one exact version, and cosign must be installed before the
// goreleaser-action step so the action verifies the binary's signature.
func TestReleaseVerifiesGoReleaser(t *testing.T) {
	raw, err := os.ReadFile("../../.github/workflows/release.yml")
	require.NoError(t, err)

	var wf workflow
	require.NoError(t, yaml.Unmarshal(raw, &wf))

	steps := wf.Jobs["release"].Steps
	cosignAt, releaserAt := -1, -1
	for i, s := range steps {
		switch {
		case strings.HasPrefix(s.Uses, "sigstore/cosign-installer@"):
			cosignAt = i
		case strings.HasPrefix(s.Uses, "goreleaser/goreleaser-action@"):
			releaserAt = i
		}
	}
	require.NotEqual(t, -1, releaserAt, "release job must run GoReleaser")

	exact := regexp.MustCompile(`^v\d+\.\d+\.\d+$`)
	assert.Regexp(t, exact, steps[releaserAt].With["version"],
		"GoReleaser must be pinned to an exact version, not a range")

	assert.NotEqual(t, -1, cosignAt, "cosign must be installed")
	assert.Less(t, cosignAt, releaserAt,
		"cosign must be installed before GoReleaser is downloaded")
}
