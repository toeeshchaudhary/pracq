// Package store persists per-card review state and an append-only review log.
package store

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type CardState struct {
	Ease         float64   `json:"ease"`
	Interval     float64   `json:"interval"` // days
	Reps         int       `json:"reps"`
	Due          time.Time `json:"due"`
	LastReviewed time.Time `json:"last,omitempty"`
}

// Review is one timestamped review event. Together they form the activity log
// that powers the streak, heatmap, and "today" counters.
type Review struct {
	Key    string    `json:"k"`
	At     time.Time `json:"t"`
	Rating int       `json:"r"`
}

// Store maps "deck:cardHash" → CardState and keeps an append-only Reviews log.
type Store struct {
	path    string
	mu      sync.Mutex
	State   map[string]*CardState `json:"state"`
	Reviews []Review              `json:"reviews"`
}

// fileLayout is the on-disk wrapper. Kept separate from Store so the public API
// can omit serialization concerns.
type fileLayout struct {
	State   map[string]*CardState `json:"state"`
	Reviews []Review              `json:"reviews"`
}

func Open(path string) (*Store, error) {
	s := &Store{path: path, State: map[string]*CardState{}}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return nil, err
	}
	if len(data) == 0 {
		return s, nil
	}
	// Try the new wrapper format first.
	var f fileLayout
	if err := json.Unmarshal(data, &f); err == nil && f.State != nil {
		s.State = f.State
		s.Reviews = f.Reviews
		return s, nil
	}
	// Fall back to the v0 format (raw map of state).
	var raw map[string]*CardState
	if err := json.Unmarshal(data, &raw); err == nil {
		s.State = raw
		return s, nil
	}
	// Corrupt; start fresh rather than crash.
	return s, nil
}

func (s *Store) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return err
	}
	f := fileLayout{State: s.State, Reviews: s.Reviews}
	data, err := json.MarshalIndent(f, "", "  ")
	if err != nil {
		return err
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, s.path)
}

func Key(deckName, cardHash string) string {
	return deckName + ":" + cardHash
}

func (s *Store) Get(key string) *CardState {
	s.mu.Lock()
	defer s.mu.Unlock()
	if st, ok := s.State[key]; ok {
		return st
	}
	return &CardState{Ease: 2.5}
}

func (s *Store) Put(key string, st *CardState) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.State[key] = st
}

// AddReview appends an event to the review log. Used to power streak / heatmap
// stats. We cap the log at a generous size to avoid unbounded growth.
func (s *Store) AddReview(key string, rating int, at time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.Reviews = append(s.Reviews, Review{Key: key, At: at, Rating: rating})
	// Trim to last 5000 events (about 5 years at 3 reviews/day).
	if len(s.Reviews) > 5000 {
		s.Reviews = s.Reviews[len(s.Reviews)-5000:]
	}
}

// DueCount returns how many of the given keys are due now-or-earlier (or new).
func (s *Store) DueCount(keys []string, now time.Time) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for _, k := range keys {
		st, ok := s.State[k]
		if !ok || st.Due.IsZero() || !st.Due.After(now) {
			n++
		}
	}
	return n
}

// ReviewsSince returns all reviews since `t` (inclusive).
func (s *Store) ReviewsSince(t time.Time) []Review {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Review, 0, 32)
	for _, r := range s.Reviews {
		if !r.At.Before(t) {
			out = append(out, r)
		}
	}
	return out
}

// AllReviews returns a copy of the full review log.
func (s *Store) AllReviews() []Review {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Review, len(s.Reviews))
	copy(out, s.Reviews)
	return out
}
