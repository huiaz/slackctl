package slack

import (
	"strings"
	"testing"
)

func TestNormalizeBlocks(t *testing.T) {
	ok := []struct{ name, in, want string }{
		{"array", `[{"type":"divider"}]`, `[{"type":"divider"}]`},
		{"template object", `{"type":"modal","title":{"type":"plain_text","text":"x"},"blocks":[ {"type":"section","text":{"type":"mrkdwn","text":"*hi*"}} ]}`,
			`[{"text":{"text":"*hi*","type":"mrkdwn"},"type":"section"}]`},
	}
	for _, tc := range ok {
		got, err := NormalizeBlocks([]byte(tc.in))
		if err != nil || got != tc.want {
			t.Errorf("%s: got %q, %v; want %q", tc.name, got, err, tc.want)
		}
	}

	bad := []struct{ name, in, errPart string }{
		{"invalid json", `[`, "invalid JSON"},
		{"empty", `[]`, "need 1-50"},
		{"no blocks key", `{"type":"modal"}`, "expected a JSON array"},
		{"missing type", `[{"text":"x"}]`, `blocks[0]: missing "type"`},
		{"too many", "[" + strings.TrimSuffix(strings.Repeat(`{"type":"divider"},`, 51), ",") + "]", "got 51"},
	}
	for _, tc := range bad {
		if _, err := NormalizeBlocks([]byte(tc.in)); err == nil || !strings.Contains(err.Error(), tc.errPart) {
			t.Errorf("%s: err = %v, want containing %q", tc.name, err, tc.errPart)
		}
	}
}
