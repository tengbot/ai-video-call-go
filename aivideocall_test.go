package aivideocall

import (
	"strings"
	"testing"
)

func TestBuildURL(t *testing.T) {
	cfg := DefaultConfig()
	got, err := BuildURL(cfg)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.HasPrefix(got, DefaultBaseURL) {
		t.Fatalf("expected prefix %s, got %s", DefaultBaseURL, got)
	}
	if !strings.Contains(got, "camera=off") {
		t.Fatalf("expected camera=off in %s", got)
	}
}
