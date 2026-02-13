package proxy

import (
	"testing"
)

func TestFetch(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping network test in short mode")
	}

	proxies, err := Fetch()
	if err != nil {
		t.Fatalf("Fetch() error = %v", err)
	}

	if proxies == nil || proxies.Len() < 1 {
		t.Fatalf("Fetch() returned %d proxies, want > 0", 0)
	}

	list, err := proxies.List()
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}

	if len(list) < 1 {
		t.Fatalf("List() returned %d proxies, want > 0", 0)
	}

	// Verify first proxy has valid host and port
	p := list[0]
	if p.Host == "" {
		t.Error("first proxy has empty host")
	}
	if p.Port <= 0 {
		t.Errorf("first proxy port = %d, want > 0", p.Port)
	}
	if p.Address() == "" {
		t.Error("Address() returned empty string")
	}
}
