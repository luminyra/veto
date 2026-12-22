package veto

import (
	"errors"
	"fmt"
	"testing"
)

// settingError is an error about one setting, as conf, seal and disc make
// them.
type settingError struct {
	field string
	err   error
}

func (e settingError) Error() string { return e.field + ": is wrong" }
func (e settingError) Field() string { return e.field }
func (e settingError) Unwrap() error { return e.err }

func TestCollectorEmpty(t *testing.T) {
	var c Collector
	c.Check("auth", nil)
	if err := c.Err(); err != nil {
		t.Fatalf("Err() = %v, want nil", err)
	}
}

func TestCollectorCollects(t *testing.T) {
	negative := errors.New("must not be negative")
	var c Collector
	c.Add("name", "REQUIRED", "is required")
	c.Addf("apps[1].id", "must be at most %d characters", 64)
	c.Check("port", errors.New("must be a number"))
	c.Check("address", Field("city", "", Required))
	c.Check("roles", Each("", []string{"admin", ""}, Required))
	c.Check("wrapped", fmt.Errorf("load: %w", Field("key", "", Required)))
	c.Check("auth.jwks", errors.Join(settingError{"ttl", negative}, settingError{"min_refresh", nil}))
	c.Check("mixed", errors.Join(Fail("TOO_SMALL", "is small"), negative))
	c.Check("", settingError{"timeout", negative})
	c.Check("cert", fmt.Errorf("load %q: %w: %w", "a.pem", errors.New("bad"), negative))
	expectError(t, c.Err(), 0,
		at("name", "REQUIRED", "is required"),
		at("apps[1].id", "INVALID", "must be at most 64 characters"),
		at("port", "INVALID", "must be a number"),
		at("address.city", "REQUIRED", "is required"),
		at("roles[1]", "REQUIRED", "is required"),
		at("wrapped.key", "REQUIRED", "is required"),
		at("auth.jwks.ttl", "INVALID", "must not be negative"),
		at("auth.jwks.min_refresh", "INVALID", "min_refresh: is wrong"),
		at("mixed", "TOO_SMALL", "is small"),
		at("mixed", "INVALID", "must not be negative"),
		at("timeout", "INVALID", "must not be negative"),
		at("cert", "INVALID", `load "a.pem": bad: must not be negative`),
	)
}

func TestCollectorLimit(t *testing.T) {
	var c Collector
	for i := range maxViolations - 1 {
		c.Addf(indexPath("apps", i), "is bad")
	}
	c.Check("nested", &Error{Violations: []Violation{at("a", "FIRST", "fits"), at("b", "SECOND", "does not")}, Omitted: 3})
	c.Add("last", "REQUIRED", "is required")
	c.Check("last", errors.New("is bad"))
	e, ok := errors.AsType[*Error](c.Err())
	if !ok || len(e.Violations) != maxViolations || e.Omitted != 6 {
		t.Fatalf("Err() = %d violations and %d omitted, want %d and 6", len(e.Violations), e.Omitted, maxViolations)
	}
	if last := e.Violations[maxViolations-1]; last.Field != "nested.a" {
		t.Errorf("last violation is of %q", last.Field)
	}
}

// Err may be read before the last violation is added.
func TestCollectorErrIsASnapshot(t *testing.T) {
	var c Collector
	c.Addf("a", "is bad")
	first := c.Err()
	c.Addf("b", "is bad")
	expectError(t, first, 0, at("a", "INVALID", "is bad"))
	expectError(t, c.Err(), 0, at("a", "INVALID", "is bad"), at("b", "INVALID", "is bad"))
}

func TestCollectorAddPanics(t *testing.T) {
	var c Collector
	expectPanic(t, func() { c.Add("a", "not a reason", "is bad") })
	expectPanic(t, func() { c.Add("a", "REASON", "") })
}
