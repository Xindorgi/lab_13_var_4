package models

import (
	"crypto/rand"
	"encoding/hex"
)

type Task struct {
	ID              string   `json:"id"`
	UserID          string   `json:"user_id"`
	Profile         string   `json:"profile,omitempty"`
	SimilarUsers    []string `json:"similar_users,omitempty"`
	Recommendations []string `json:"recommendations,omitempty"`
	Status          string   `json:"status,omitempty"`
}

func NewTask(userID string) *Task {
	return &Task{
		ID:     generateID(),
		UserID: userID,
	}
}

func generateID() string {
	return "task-" + randomString(8)
}

func randomString(length int) string {
	b := make([]byte, length)
	if _, err := rand.Read(b); err != nil {
		return "00000000"
	}
	return hex.EncodeToString(b)[:length]
}
