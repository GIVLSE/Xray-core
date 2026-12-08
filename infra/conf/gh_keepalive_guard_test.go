package conf

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestGHLegacyKeepAliveGuard(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		fail bool
	}{
		{"normal", `{"mode":"packet-up","extra":{}}`, false},
		{"disabledRoot", `{"muxKeepAliveSecs":0,"muxKeepAliveBytes":"0-0"}`, false},
		{"disabledExtra", `{"extra":{"muxKeepAliveSecs":"0","muxKeepAliveBytes":0}}`, false},
		{"activeRoot", `{"muxKeepAliveSecs":15}`, true},
		{"activeExtra", `{"extra":{"muxKeepAliveSecs":"10-20"}}`, true},
		{"paddingOnly", `{"extra":{"muxKeepAliveBytes":"50-100"}}`, true},
		{"rootCannotBeHidden", `{"muxKeepAliveSecs":15,"extra":{}}`, true},
		{"negative", `{"muxKeepAliveSecs":-1}`, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var c SplitHTTPConfig
			if err := json.Unmarshal([]byte(tc.raw), &c); err != nil {
				t.Fatal(err)
			}
			_, err := c.Build()
			if tc.fail {
				if err == nil || !strings.Contains(err.Error(), "not supported by this RC") {
					t.Fatalf("expected explicit legacy keepalive error, got %v", err)
				}
			} else if err != nil {
				t.Fatal(err)
			}
		})
	}
}
