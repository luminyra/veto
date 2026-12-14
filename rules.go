package veto

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// show writes a bound for a message. Durations are written as they are
// usually typed, 24h rather than 24h0m0s.
func show(v any) string {
	d, ok := v.(time.Duration)
	if !ok {
		return fmt.Sprint(v)
	}
	s := d.String()
	s, _ = strings.CutSuffix(s, "m0s")
	if s != d.String() {
		s += "m"
	}
	if t, ok := strings.CutSuffix(s, "h0m"); ok {
		s = t + "h"
	}
	return s
}

// Required rejects the zero value of T. For a string it rejects only "":
// a string of spaces passes. Trim input before validating it, or add a rule
// such as [MinRunes] or [Match], when blank text must be rejected.
func Required[T comparable](v T) error {
	var zero T
	if v == zero {
		return violation("REQUIRED", "is required")
	}
	return nil
}

// OneOf accepts any of the supplied values. It panics if values is empty.
func OneOf[T comparable](values ...T) Rule[T] {
	if len(values) == 0 {
		panic("veto: OneOf requires at least one value")
	}
	values = slices.Clone(values)
	names := make([]string, min(len(values), 10))
	for i := range names {
		names[i] = show(values[i])
	}
	message := "must be one of " + strings.Join(names, ", ")
	if len(values) > len(names) {
		message += ", …"
		names = append(names, "…")
	}
	params := map[string]any{"values": names}
	return func(v T) error {
		if slices.Contains(values, v) {
			return nil
		}
		return violationWith("ONE_OF", message, params)
	}
}

// Min accepts values at or above n. Like Max and Between, it rejects NaN.
func Min[T cmp.Ordered](n T) Rule[T] {
	bound := show(n)
	message := "must be at least " + bound
	params := map[string]any{"min": bound}
	return func(v T) error {
		if !(v >= n) {
			return violationWith("TOO_SMALL", message, params)
		}
		return nil
	}
}

// Max accepts values at or below n.
func Max[T cmp.Ordered](n T) Rule[T] {
	bound := show(n)
	message := "must be at most " + bound
	params := map[string]any{"max": bound}
	return func(v T) error {
		if !(v <= n) {
			return violationWith("TOO_LARGE", message, params)
		}
		return nil
	}
}

// Between accepts both bounds and the values between them. It panics if lo
// is greater than hi.
func Between[T cmp.Ordered](lo, hi T) Rule[T] {
	if lo > hi {
		panic("veto: Between requires lo <= hi")
	}
	low, high := show(lo), show(hi)
	message := "must be between " + low + " and " + high
	params := map[string]any{"min": low, "max": high}
	return func(v T) error {
		if !(v >= lo && v <= hi) {
			return violationWith("OUT_OF_RANGE", message, params)
		}
		return nil
	}
}

// NotEmpty accepts any slice with at least one element.
func NotEmpty[S ~[]E, E any](s S) error {
	return Required(len(s))
}

// Unique reports the first repetition of each duplicated element. The path
// identifies the repeated index, and the description names the first index.
func Unique[S ~[]E, E comparable](s S) error {
	var out Error
	if len(s) <= 16 {
		for j, value := range s {
			first := -1
			for i, previous := range s[:j] {
				if previous == value {
					if first >= 0 {
						first = -1
						break
					}
					first = i
				}
			}
			if first >= 0 {
				out.addDuplicate(first, j)
			}
		}
	} else {
		firsts := make(map[E]int, len(s))
		for j, value := range s {
			first, found := firsts[value]
			switch {
			case !found:
				firsts[value] = j
			case first >= 0:
				out.addDuplicate(first, j)
				firsts[value] = -1
			}
		}
	}
	return out.result()
}

func (e *Error) addDuplicate(first, repeated int) {
	if len(e.Violations) == maxViolations {
		e.Omitted++
		return
	}
	e.Violations = append(e.Violations, Violation{
		Field:   indexPath("", repeated),
		Reason:  "DUPLICATE",
		Message: "duplicates the item at index " + strconv.Itoa(first),
		Params:  map[string]any{"index": first},
	})
}

// MinItems accepts a slice of at least n elements. It panics for a negative
// n. Like MaxItems, it needs the element type, as in MinItems[string](2).
func MinItems[E any](n int) Rule[[]E] {
	message := countMessage("must have at least ", n, "item")
	params := map[string]any{"count": n}
	return func(s []E) error {
		if len(s) < n {
			return violationWith("TOO_FEW", message, params)
		}
		return nil
	}
}

// MaxItems accepts a slice of at most n elements. It panics for a negative n.
func MaxItems[E any](n int) Rule[[]E] {
	message := countMessage("must have at most ", n, "item")
	params := map[string]any{"count": n}
	return func(s []E) error {
		if len(s) > n {
			return violationWith("TOO_MANY", message, params)
		}
		return nil
	}
}

func countMessage(prefix string, n int, unit string) string {
	if n < 0 {
		panic("veto: count limit cannot be negative")
	}
	if n != 1 {
		unit += "s"
	}
	return prefix + strconv.Itoa(n) + " " + unit
}
