package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseReadOnly(t *testing.T) {
	t.Run("accepts the documented boolean forms", func(t *testing.T) {
		cases := map[string]bool{
			"":        false,
			"true":    true,
			"TRUE":    true,
			"True":    true,
			"1":       true,
			"t":       true,
			"false":   false,
			"0":       false,
			"f":       false,
			" true ":  true,
			"false\n": false,
		}
		for raw, want := range cases {
			got, err := parseReadOnly(raw)
			assert.NoError(t, err, "value %q", raw)
			assert.Equal(t, want, got, "value %q", raw)
		}
	})

	t.Run("rejects any other value instead of turning read-only off", func(t *testing.T) {
		for _, raw := range []string{"yes", "on", "Y", "enabled", "readonly", "2", "tru"} {
			got, err := parseReadOnly(raw)
			assert.Error(t, err, "value %q", raw)
			assert.Contains(t, err.Error(), raw)
			assert.False(t, got, "value %q", raw)
		}
	})
}
