package main

import (
	"bytes"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunSession(t *testing.T) {
	path := filepath.Join(t.TempDir(), "t.json")
	steps := []struct {
		args []string
		want string
	}{
		{[]string{"add", "Learn slices"}, "Added task 1\n"},
		{[]string{"add", "Finish Lab 8"}, "Added task 2\n"},
		{[]string{"list"}, "1 [ ] Learn slices\n2 [ ] Finish Lab 8\n"},
		{[]string{"complete", "1"}, "Completed task 1\n"},
		{[]string{"list", "--filter=pending"}, "2 [ ] Finish Lab 8\n"},
		{[]string{"list", "--filter=done"}, "1 [x] Learn slices\n"},
		{[]string{"delete", "2"}, "Deleted task 2\n"},
	}
	for _, s := range steps {
		var out bytes.Buffer
		if err := run(s.args, path, &out); err != nil {
			t.Fatalf("%v: %v", s.args, err)
		}
		if out.String() != s.want {
			t.Errorf("%v: got %q, want %q", s.args, out.String(), s.want)
		}
	}
}

func TestRunErrors(t *testing.T) {
	tests := [][]string{
		{},
		{"bogus"},
		{"add"},
		{"add", "  "},
		{"complete"},
		{"complete", "abc"},
		{"complete", "99"},
		{"delete", "99"},
		{"list", "--filter=nope"},
		{"list", "--bad-flag"},
	}
	for _, args := range tests {
		path := filepath.Join(t.TempDir(), "t.json")
		var out bytes.Buffer
		if err := run(args, path, &out); err == nil {
			t.Errorf("%v: expected error, output %q", args, out.String())
		}
	}
}

func TestRunBadStoreFile(t *testing.T) {
	err := run([]string{"list"}, t.TempDir(), &bytes.Buffer{})
	if err == nil || !strings.Contains(err.Error(), "read") {
		t.Errorf("err = %v", err)
	}
}
