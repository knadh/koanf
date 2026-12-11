package koanf_test

import (
	"testing"

	"github.com/knadh/koanf/parsers/json"
	"github.com/knadh/koanf/providers/confmap"
	"github.com/knadh/koanf/providers/rawbytes"
	"github.com/knadh/koanf/v2"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// An element that is not a valid bool must not be silently coerced to false:
// the whole slice and the whole map are rejected instead.
func TestBoolsInvalidElement(t *testing.T) {
	k := koanf.New(".")

	require.NoError(t, k.Load(confmap.Provider(map[string]any{
		"bools":   []any{"true", "notabool"},
		"boolmap": map[string]any{"ok": "true", "bad": "notabool"},
	}, "."), nil))

	assert.Empty(t, k.Bools("bools"))
	assert.Empty(t, k.BoolMap("boolmap"))

	// The same values loaded from JSON go through the same path.
	k2 := koanf.New(".")
	require.NoError(t, k2.Load(rawbytes.Provider([]byte(`{"bools": ["true", "notabool"]}`)), json.Parser()))
	assert.Empty(t, k2.Bools("bools"))
}
