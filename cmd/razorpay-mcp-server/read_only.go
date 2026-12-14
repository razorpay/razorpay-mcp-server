package main

import (
	"fmt"
	"strconv"
	"strings"
)

// parseReadOnly parses the read-only setting strictly. viper.GetBool turns any
// value it cannot parse (yes, on, Y) into false, which would register the
// write tools for an operator who asked for read-only mode. An empty value
// means the setting was not given and keeps the default, false.
func parseReadOnly(raw string) (bool, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return false, nil
	}

	readOnly, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf(
			"invalid read-only setting %q: use true or false", raw)
	}

	return readOnly, nil
}
