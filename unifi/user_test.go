package unifi

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserUnmarshalJSONDevIdOverride(t *testing.T) {
	t.Parallel()
	for name, tc := range map[string]struct {
		json     string
		expected int
	}{
		"number":       {`{"dev_id_override": 1908}`, 1908},
		"string":       {`{"dev_id_override": "1908"}`, 1908},
		"empty string": {`{"dev_id_override": ""}`, 0},
		"missing":      {`{}`, 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var u User
			require.NoError(t, json.Unmarshal([]byte(tc.json), &u))
			assert.Equal(t, tc.expected, u.DevIdOverride)
		})
	}
}
