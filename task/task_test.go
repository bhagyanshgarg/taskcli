package task

import (
	"errors"
	"testing"
)

func sample() *List {
	l := &List{}
	l.Add("one")
	l.Add("two")
	l.Add("three")
	l.Complete(2)
	return l
}

func TestAdd(t *testing.T) {
	tests := []struct {
		name    string
		title   string
		wantErr error
		wantID  int
	}{
		{"normal", "Learn slices", nil, 1},
		{"trims spaces", "  padded  ", nil, 1},
		{"empty", "", ErrEmptyTitle, 0},
		{"blank", "   ", ErrEmptyTitle, 0},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var l List
			got, err := l.Add(tc.title)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if got.ID != tc.wantID {
				t.Errorf("ID = %d, want %d", got.ID, tc.wantID)
			}
			if tc.wantErr != nil && len(l.Tasks) != 0 {
				t.Error("rejected title was still stored")
			}
		})
	}
}

func TestAddIDsNeverReused(t *testing.T) {
	l := sample()
	l.Delete(3)
	got, _ := l.Add("four")
	if got.ID != 4 {
		t.Errorf("ID = %d, want 4", got.ID)
	}
}

func TestComplete(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		wantErr error
	}{
		{"existing", 1, nil},
		{"already done", 2, nil},
		{"unknown", 99, ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := sample()
			err := l.Complete(tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil {
				for _, task := range l.Tasks {
					if task.ID == tc.id && !task.Done {
						t.Error("task not marked done")
					}
				}
			}
		})
	}
}

func TestDelete(t *testing.T) {
	tests := []struct {
		name    string
		id      int
		wantLen int
		wantErr error
	}{
		{"first", 1, 2, nil},
		{"last", 3, 2, nil},
		{"unknown", 99, 3, ErrNotFound},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			l := sample()
			err := l.Delete(tc.id)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if len(l.Tasks) != tc.wantLen {
				t.Errorf("len = %d, want %d", len(l.Tasks), tc.wantLen)
			}
			for _, task := range l.Tasks {
				if tc.wantErr == nil && task.ID == tc.id {
					t.Error("task still present")
				}
			}
		})
	}
}

func TestFilter(t *testing.T) {
	tests := []struct {
		name    string
		filter  string
		wantIDs []int
		wantErr error
	}{
		{"all", "all", []int{1, 2, 3}, nil},
		{"default", "", []int{1, 2, 3}, nil},
		{"pending", "pending", []int{1, 3}, nil},
		{"done", "done", []int{2}, nil},
		{"invalid", "later", nil, ErrInvalidFilter},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := sample().Filter(tc.filter)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if len(got) != len(tc.wantIDs) {
				t.Fatalf("got %d tasks, want %d", len(got), len(tc.wantIDs))
			}
			for i, task := range got {
				if task.ID != tc.wantIDs[i] {
					t.Errorf("got[%d].ID = %d, want %d", i, task.ID, tc.wantIDs[i])
				}
			}
		})
	}
}
