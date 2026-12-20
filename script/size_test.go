package script

import "testing"

func TestScriptUnder1024Bytes(t *testing.T) {
	if len(JS) == 0 || len(JS) >= 1024 {
		t.Fatalf("a.js is %d bytes, want 1..1023", len(JS))
	}
}
