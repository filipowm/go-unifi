package unifi

import (
	"encoding/json"
	"testing"
)

func TestUserFingerprintIDNumberOrString(t *testing.T) {
	for _, tc := range []struct {
		name, input string
		want        int
	}{
		{"legacy number", `{"dev_id_override":42}`, 42},
		{"postgres string", `{"dev_id_override":"42"}`, 42},
		{"zero number", `{"dev_id_override":0}`, 0},
		{"zero string", `{"dev_id_override":"0"}`, 0},
		{"absent", `{}`, 0},
		{"null", `{"dev_id_override":null}`, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var user User
			if err := json.Unmarshal([]byte(tc.input), &user); err != nil {
				t.Fatal(err)
			}
			if user.DevIdOverride != tc.want {
				t.Fatalf("got %d want %d", user.DevIdOverride, tc.want)
			}
			encoded, err := json.Marshal(user)
			if err != nil {
				t.Fatal(err)
			}
			var result map[string]any
			if err := json.Unmarshal(encoded, &result); err != nil {
				t.Fatal(err)
			}
			if tc.want != 0 && result["dev_id_override"] != float64(tc.want) {
				t.Fatal("outbound fingerprint must remain a JSON integer")
			}
		})
	}
}

func TestUserFingerprintIDRejectsInvalid(t *testing.T) {
	for _, value := range []string{`""`, `"not-a-number"`, `true`, `{}`, `[]`, `1.5`, `"1.5"`, `1e3`, `"1e3"`, `92233720368547758080`, `"92233720368547758080"`} {
		t.Run(value, func(t *testing.T) {
			var user User
			if err := json.Unmarshal([]byte(`{"dev_id_override":`+value+`}`), &user); err == nil {
				t.Fatal("invalid fingerprint must fail decoding")
			}
		})
	}
}
