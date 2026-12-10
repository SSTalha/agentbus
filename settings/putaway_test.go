package settings

import (
	"strings"
	"testing"
	"time"
)

// [workspaces] put_away_after_minutes: 30 by default, 0 is off, below 0 or
// past a year is refused, and the starter file writes it.
func TestPutAwayAfter(t *testing.T) {
	if d, on := DefaultPolicy().PutAwayAfter(); !on || d != 30*time.Minute {
		t.Fatalf("default: %v %v", d, on)
	}
	p, err := ParsePolicy([]byte("[workspaces]\nput_away_after_minutes = 0\n"))
	if err != nil {
		t.Fatal(err)
	}
	if _, on := p.PutAwayAfter(); on {
		t.Fatal("0 is off")
	}
	if _, err := ParsePolicy([]byte("[workspaces]\nput_away_after_minutes = -1\n")); err == nil {
		t.Fatal("below 0 is refused")
	}
	// A year is the most: 153722868 minutes overflows to a negative wait.
	if _, err := ParsePolicy([]byte("[workspaces]\nput_away_after_minutes = 525600\n")); err != nil {
		t.Fatalf("a year is allowed: %v", err)
	}
	for _, m := range []string{"525601", "153722868", "99999999999"} {
		if _, err := ParsePolicy([]byte("[workspaces]\nput_away_after_minutes = " + m + "\n")); err == nil {
			t.Fatalf("%s minutes is refused", m)
		}
	}
	if !strings.Contains(PolicyStarter, "put_away_after_minutes = 30") {
		t.Fatal("the starter file holds the key")
	}
	p, err = DecodePolicy([]byte(`{"workspaces":{"put_away_after_minutes":5}}`))
	if d, on := p.PutAwayAfter(); err != nil || !on || d != 5*time.Minute {
		t.Fatalf("JSON: %v %v %v", d, on, err)
	}
}
