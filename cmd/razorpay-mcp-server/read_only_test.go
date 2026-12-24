package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestParseReadOnly(t *testing.T) {
	t.Run("accepts the documented boolean forms", func(t *testing.T) {
		cases := []struct {
			raw  string
			want bool
		}{
			{raw: "", want: false},
			{raw: "true", want: true},
			{raw: "TRUE", want: true},
			{raw: "True", want: true},
			{raw: "1", want: true},
			{raw: "t", want: true},
			{raw: "false", want: false},
			{raw: "0", want: false},
			{raw: "f", want: false},
			{raw: "\ttrue\t", want: true},
			{raw: "false\n", want: false},
		}
		for _, tc := range cases {
			got, err := parseReadOnly(tc.raw)
			assert.NoError(t, err, "value %q", tc.raw)
			assert.Equal(t, tc.want, got, "value %q", tc.raw)
		}
	})

	t.Run("rejects other values instead of disabling read-only",
		func(t *testing.T) {
			invalid := []string{
				"yes", "on", "Y", "enabled", "readonly", "2", "tru",
			}
			for _, raw := range invalid {
				got, err := parseReadOnly(raw)
				assert.Error(t, err, "value %q", raw)
				assert.Contains(t, err.Error(), raw)
				assert.False(t, got, "value %q", raw)
			}
		})
}
