package store

import "time"

type Rating int

const (
	RateAgain Rating = 1
	RateHard  Rating = 2
	RateGood  Rating = 3
	RateEasy  Rating = 4
)

// Apply mutates a CardState in place according to an SM-2 lite scheme.
// Intervals are in days; due is the absolute next-review timestamp.
func Apply(s *CardState, r Rating, now time.Time) {
	if s.Ease == 0 {
		s.Ease = 2.5
	}
	switch r {
	case RateAgain:
		s.Reps = 0
		s.Interval = 0
		s.Ease -= 0.2
	case RateHard:
		if s.Interval < 1 {
			s.Interval = 1
		} else {
			s.Interval = s.Interval * 1.2
		}
		s.Ease -= 0.15
		s.Reps++
	case RateGood:
		if s.Interval == 0 {
			s.Interval = 1
		} else {
			s.Interval = s.Interval * s.Ease
		}
		s.Reps++
	case RateEasy:
		if s.Interval == 0 {
			s.Interval = 3
		} else {
			s.Interval = s.Interval * s.Ease * 1.3
		}
		s.Ease += 0.15
		s.Reps++
	}
	if s.Ease < 1.3 {
		s.Ease = 1.3
	}
	hours := s.Interval * 24
	s.Due = now.Add(time.Duration(hours * float64(time.Hour)))
	s.LastReviewed = now
}
