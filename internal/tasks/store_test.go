package tasks

import "testing"

func TestCreateGetUpdateDelete(t *testing.T) {
	s := NewStore()
	created := s.Create("learn Kubernetes")
	if created.ID != 1 || created.Title != "learn Kubernetes" {
		t.Fatalf("unexpected created task: %+v", created)
	}
	updated, err := s.Update(created.ID, "learn Go", true)
	if err != nil || !updated.Done || updated.Title != "learn Go" {
		t.Fatalf("update failed: %+v, %v", updated, err)
	}
	if err := s.Delete(created.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Get(created.ID); err != ErrNotFound {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
