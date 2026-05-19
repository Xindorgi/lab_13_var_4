package models

import "testing"

func TestNewTask(t *testing.T) {
	task := NewTask("user123")
	if task.UserID != "user123" {
		t.Errorf("expected userID 'user123', got %s", task.UserID)
	}
	if task.ID == "" {
		t.Error("expected non-empty task ID")
	}
	if len(task.ID) != 13 {
		t.Errorf("expected task ID length 13, got %d", len(task.ID))
	}
}

func TestTaskFields(t *testing.T) {
	task := NewTask("user1")
	task.Profile = "test"
	task.SimilarUsers = []string{"u1", "u2"}
	task.Recommendations = []string{"itemA"}
	task.Status = "done"

	if len(task.SimilarUsers) != 2 {
		t.Error("wrong similar users length")
	}
}
