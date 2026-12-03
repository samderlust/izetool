package scaffold

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Status says what applying a step will do.
type Status string

// Step statuses.
const (
	Create    Status = "create"
	Overwrite Status = "overwrite"
	Identical Status = "identical"
	Skip      Status = "skip"
	Conflict  Status = "conflict"
	// Insert changes an existing file by inserting text.
	Insert Status = "insert"
)

// Policy decides what happens to existing files with different content.
type Policy int

// Policies for existing files.
const (
	PolicyFail Policy = iota
	PolicyOverwrite
	PolicySkip
)

// Step is an action with its planned status.
type Step struct {
	Action
	Status Status
	// Differs is set on a conflict caused by different content, which
	// can be resolved by overwriting or skipping (unlike a file where a
	// folder should be).
	Differs bool
}

// parentIsFile reports whether a folder in rel's path exists in dest as a
// file. Windows reports such a path as not existing; Unix as ENOTDIR.
func parentIsFile(dest, rel string) bool {
	for dir := filepath.Dir(rel); dir != "." && dir != string(filepath.Separator); dir = filepath.Dir(dir) {
		if info, err := os.Stat(filepath.Join(dest, dir)); err == nil {
			return !info.IsDir()
		}
	}
	return false
}

// Plan compares actions with what is already in dest.
func Plan(actions []Action, dest string, policy Policy) ([]Step, error) {
	steps := make([]Step, 0, len(actions))
	for _, a := range actions {
		target := filepath.Join(dest, a.Path)
		info, err := os.Stat(target)

		var st Status
		switch {
		case errors.Is(err, fs.ErrNotExist) && !parentIsFile(dest, a.Path):
			st = Create
		case err != nil:
			st = Conflict // e.g. a parent path is a file
		case a.Dir && info.IsDir():
			st = Identical
		case a.Dir || info.IsDir():
			st = Conflict // a file where a folder should be, or the reverse
		case a.Touch:
			st = Identical
		default:
			cur, err := os.ReadFile(target)
			if err != nil {
				return nil, fmt.Errorf("read %s: %w", target, err)
			}
			switch {
			case bytes.Equal(cur, a.Content):
				st = Identical
			case a.Insert:
				st = Insert
			case policy == PolicyOverwrite:
				st = Overwrite
			case policy == PolicySkip:
				st = Skip
			default:
				st = Conflict
			}
		}
		steps = append(steps, Step{Action: a, Status: st, Differs: st == Conflict && !a.Dir && info != nil && !info.IsDir()})
	}
	return steps, nil
}

// Count returns how many steps have status s.
func Count(steps []Step, s Status) int {
	n := 0
	for _, st := range steps {
		if st.Status == s {
			n++
		}
	}
	return n
}

// PrintPlan writes one line per step, leaving out folders that already exist.
func PrintPlan(w io.Writer, steps []Step) {
	for _, s := range steps {
		if s.Dir && s.Status == Identical {
			continue
		}
		name := s.Path
		if s.Dir {
			name += string(filepath.Separator)
		}
		fmt.Fprintf(w, "  %-9s %s\n", s.Status, name)
	}
}

// Apply creates and overwrites what the plan says. Steps are applied in
// order; it stops at the first error.
func Apply(steps []Step, dest string) error {
	for _, s := range steps {
		if s.Status != Create && s.Status != Overwrite && s.Status != Insert {
			continue
		}
		target := filepath.Join(dest, s.Path)
		if s.Dir {
			if err := os.MkdirAll(target, 0o755); err != nil {
				return fmt.Errorf("create folder %s: %w", target, err)
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return fmt.Errorf("create folder %s: %w", filepath.Dir(target), err)
		}
		mode := s.Mode
		if mode == 0 {
			mode = 0o644
		}
		if err := os.WriteFile(target, s.Content, mode); err != nil {
			return fmt.Errorf("write %s: %w", target, err)
		}
	}
	return nil
}
