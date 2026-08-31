package models

import (
	"testing"

	"snippetbox.shokuya.net/internal/assert"
)

func TestUserModelExists(t *testing.T) {
	if testing.Short() {
		t.Skip("models: skipping integration test")
	}
	tests := []struct {
		name   string
		userID int
		want   bool
	}{
		{
			name:   "Valid id",
			userID: 1,
			want:   true,
		},
		{
			name:   "Zero id",
			userID: 0,
			want:   false,
		},
		{
			name:   "Invalid id",
			userID: 2,
			want:   false,
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			db := newTestDB(t)
			m := &UserModel{db}
			exists, err := m.Exists(test.userID)
			assert.Equal(t, exists, test.want)
			assert.NilError(t, err)
		})
	}
}
