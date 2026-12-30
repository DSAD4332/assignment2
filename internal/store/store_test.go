package store

import "testing"

func TestStore(t *testing.T) {
	s := NewStore[string, string]()

	s.Set("name", "Alice")

	value, exists := s.Get("name")
	if !exists || value != "Alice" {
		t.Fatal("Get failed")
	}

	snapshot := s.Snapshot()
	snapshot["name"] = "Bob"

	value, _ = s.Get("name")
	if value != "Alice" {
		t.Fatal("Snapshot modified original map")
	}

	if !s.Delete("name") {
		t.Fatal("Delete failed")
	}

	if _, exists := s.Get("name"); exists {
		t.Fatal("Key was not deleted")
	}
}
