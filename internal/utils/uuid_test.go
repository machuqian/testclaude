package utils

import (
	"regexp"
	"testing"
)

func TestNewUUID(t *testing.T) {
	uuid := NewUUID()

	// UUID v4 format: xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx
	// where x is any hexadecimal digit and y is one of 8, 9, a, or b
	pattern := `^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`
	matched, err := regexp.MatchString(pattern, uuid)
	if err != nil {
		t.Fatalf("Failed to match UUID pattern: %v", err)
	}
	if !matched {
		t.Errorf("NewUUID() = %q, does not match UUID v4 format", uuid)
	}
}

func TestNewUUID_Uniqueness(t *testing.T) {
	// Generate multiple UUIDs and verify they are unique
	uuids := make(map[string]bool)
	for i := 0; i < 1000; i++ {
		uuid := NewUUID()
		if uuids[uuid] {
			t.Errorf("NewUUID() generated duplicate UUID: %s", uuid)
		}
		uuids[uuid] = true
	}
}

func TestNewUUID_NonEmpty(t *testing.T) {
	uuid := NewUUID()
	if uuid == "" {
		t.Error("NewUUID() returned empty string")
	}
}

func BenchmarkNewUUID(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewUUID()
	}
}
