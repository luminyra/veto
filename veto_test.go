package veto

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func expectError(t *testing.T, err error, omitted int, want ...Violation) *Error {
	t.Helper()
	e, ok := errors.AsType[*Error](err)
	if !ok || e.Omitted != omitted || !slices.EqualFunc(e.Violations, want, same) {
		t.Fatalf("error = %#v, want %v (omitted %d)", err, want, omitted)
	}
	return e
}

func expectPanic(t *testing.T, fn func()) {
	t.Helper()
	defer func() {
		if recover() == nil {
			t.Fatal("expected panic")
		}
	}()
	fn()
}

func TestFail(t *testing.T) {
	for _, reason := range []string{"AB", "A1", "REQUIRED", "A" + strings.Repeat("_", 61) + "9"} {
		e := expectError(t, Fail(reason, "%s remains literal"), 0, at("", reason, "%s remains literal"))
		if e.Error() != "%s remains literal" {
			t.Fatal(e)
		}
	}
	for _, reason := range []string{"", "A", "A_", "aA", "1A", "A-B", "A B", "AB\n", "ÉA", strings.Repeat("A", 64)} {
		expectPanic(t, func() { _ = Fail(reason, "message") })
	}
	expectPanic(t, func() { _ = Fail("VALID", "") })
}

func TestNewRule(t *testing.T) {
	sku := NewRule("SKU", "must be a SKU", func(s string) bool { return strings.HasPrefix(s, "SKU-") })
	if sku("SKU-1") != nil {
		t.Fatal("NewRule rejected a valid value")
	}
	expectError(t, Field("sku", "x", sku), 0, at("sku", "SKU", "must be a SKU"))
	// A malformed reason panics when the rule is created, not when a value
	// fails it.
	for _, reason := range []string{"", "A", "sku", "A-B", strings.Repeat("A", 64)} {
		expectPanic(t, func() { _ = NewRule(reason, "message", func(string) bool { return true }) })
	}
	expectPanic(t, func() { _ = NewRule("VALID", "", func(string) bool { return true }) })
	expectPanic(t, func() { _ = NewRule[string]("VALID", "message", nil) })
}

func TestItems(t *testing.T) {
	role := NewRule("ROLE", "must be a role", func(s string) bool { return s == "admin" || s == "viewer" })
	if Field("roles", []string{"admin", "viewer"}, NotEmpty, Items(Required, role)) != nil {
		t.Fatal("Items rejected valid elements")
	}
	expectError(t, Field("roles", []string{"admin", "", "owner"}, NotEmpty, Items(Required, role)), 0,
		at("roles[1]", "REQUIRED", "is required"),
		at("roles[2]", "ROLE", "must be a role"))
	// It stops at the first failing rule of the field, as Field does.
	expectError(t, Field("roles", []string(nil), NotEmpty, Items(role)), 0, at("roles", "REQUIRED", "is required"))
	expectError(t, Check([]string{"x"}, Items(role)), 0, at("[0]", "ROLE", "must be a role"))
	optional := Optional(Items(role))
	if optional(nil) != nil {
		t.Fatal("Optional(Items) rejected nil")
	}
	expectError(t, Field("roles", &[]string{"x"}, optional), 0, at("roles[0]", "ROLE", "must be a role"))
	stop := errors.New("stop")
	if err := Check([]int{1}, Items(func(int) error { return stop })); err != stop {
		t.Fatalf("Items must pass other errors through, got %v", err)
	}
}

func TestFieldAndNestedPaths(t *testing.T) {
	city := &Error{Violations: []Violation{at("city", "REQUIRED", "is required")}}
	rule := func(int) error { return fmt.Errorf("wrapped: %w", city) }
	a := expectError(t, Field("address", 0, rule), 0, at("address.city", "REQUIRED", "is required"))
	b := expectError(t, Field("billing", 0, rule), 0, at("billing.city", "REQUIRED", "is required"))
	if city.Violations[0].Field != "city" || a == b {
		t.Fatal("prefixing mutated or reused a violation")
	}
	expectError(t, Field("", 0, rule), 0, city.Violations...)
	expectError(t, Check(0, rule), 0, city.Violations...)
	index := func(int) error {
		return &Error{Violations: []Violation{at("[3]", "DUPLICATE", "duplicates the item at index 0")}}
	}
	expectError(t, Field("roles", 0, index), 0, at("roles[3]", "DUPLICATE", "duplicates the item at index 0"))
	err := Field("a", 0, func(int) error {
		return Each("b", []int{1, 2, 3}, func(n int) error {
			if n == 3 {
				return Field("c", n, func(int) error { return Fail("INVALID", "failed") })
			}
			return nil
		})
	})
	expectError(t, err, 0, at("a.b[2].c", "INVALID", "failed"))
	expectError(t, Each("", []int{0}, func(int) error { return Fail("INVALID", "failed") }), 0, at("[0]", "INVALID", "failed"))
}

func TestStopsAndPassesThrough(t *testing.T) {
	failure := errors.New("service unavailable")
	fail := func(int) error { return Fail("INVALID", "invalid") }
	unexpected := func(int) error { t.Fatal("ran after failure"); return nil }
	if e := Field("value", 0, fail, unexpected); e.Error() != "value invalid" {
		t.Fatal(e)
	}
	ordinary := func(int) error { return failure }
	for _, err := range []error{Field("x", 0, ordinary, unexpected), Each("items", []int{1, 2}, ordinary, unexpected), All(Fail("INVALID", "invalid"), failure)} {
		if err != failure || !errors.Is(err, failure) {
			t.Fatalf("did not preserve error: %v", err)
		}
	}
	n := 0
	err := Each("items", []int{1, 2, 3}, func(v int) error {
		n++
		if v == 2 {
			return failure
		}
		return fail(v)
	})
	if err != failure || n != 2 {
		t.Fatal(err, n)
	}
	if Field("x", 1) != nil || Each("x", []int(nil), unexpected) != nil || Each("x", []int{1, 2}) != nil || All(nil, nil) != nil {
		t.Fatal("a legal value was rejected")
	}
}

func TestAllLimitAndFormatting(t *testing.T) {
	one := &Error{Violations: []Violation{at("name", "REQUIRED", "is required")}}
	two := Fail("EMAIL", "must be an email address")
	err := All(nil, fmt.Errorf("wrapped: %w", one), nil, two)
	expectError(t, err, 0, one.Violations[0], at("", "EMAIL", "must be an email address"))
	if err.Error() != "name is required; must be an email address" {
		t.Fatal(err)
	}
	many := make([]error, 103)
	for i := range many {
		many[i] = one
	}
	bounded := All(many...)
	combined := All(bounded, two)
	e, ok := errors.AsType[*Error](combined)
	if !ok || len(e.Violations) != 100 || e.Omitted != 4 || !strings.HasSuffix(e.Error(), "; and 4 more") {
		t.Fatal(combined)
	}
	inner := Field("parent", 0, func(int) error { return combined })
	if len(inner.(*Error).Violations) != 100 || inner.(*Error).Omitted != 4 || e.Violations[0].Field != "name" {
		t.Fatal(inner)
	}
	if out := (&Error{Omitted: 1}).Error(); out != "and 1 more" {
		t.Fatal(out)
	}
	repeated := Each("items", make([]int, 102), func(int) error { return two }).(*Error)
	if len(repeated.Violations) != 100 || repeated.Omitted != 2 || repeated.Violations[99].Field != "items[99]" {
		t.Fatal(repeated)
	}
}

func TestOptionalAndWhen(t *testing.T) {
	rules := []Rule[int]{func(int) error { return Fail("INVALID", "invalid") }}
	optional := Optional(rules...)
	rules[0] = func(int) error { return nil }
	if optional(nil) != nil {
		t.Fatal("nil pointer must be accepted")
	}
	n := 0
	expectError(t, optional(&n), 0, at("", "INVALID", "invalid"))
	expectError(t, Field("value", &n, optional), 0, at("value", "INVALID", "invalid"))
	err := errors.New("failed")
	if When(false, err) != nil || When(true, err) != err {
		t.Fatal("wrong conditional result")
	}
}

func TestUnwrap(t *testing.T) {
	var items []error
	for i := range 101 {
		items = append(items, Field("item", i, Max(-1)))
	}
	err := All(append([]error{Field("name", "", Required[string])}, items...)...)
	parts := err.(interface{ Unwrap() []error }).Unwrap()
	if len(parts) != 101 {
		t.Fatalf("parts = %d, want 100 violations and the omitted count", len(parts))
	}
	first, ok := parts[0].(interface{ Field() string })
	if !ok || first.Field() != "name" || parts[0].Error() != "is required" {
		t.Fatalf("first part = %v", parts[0])
	}
	if got := parts[100].Error(); got != "and 2 more" {
		t.Fatalf("last part = %q", got)
	}
	if _, ok := errors.AsType[*Error](err); !ok {
		t.Fatal("the error is no longer an *Error")
	}
}

// at builds the expected violation; [same] ignores Params, which
// TestParams checks.
func at(field, reason, message string) Violation {
	return Violation{Field: field, Reason: reason, Message: message}
}

func same(a, b Violation) bool {
	return a.Field == b.Field && a.Reason == b.Reason && a.Message == b.Message
}

func TestAllJoinedViolations(t *testing.T) {
	db := errors.New("database")
	a, b := Fail("ONE", "one"), Fail("TWO", "two")
	for _, err := range []error{errors.Join(db, a), fmt.Errorf("wrapped: %w", errors.Join(b, db))} {
		if !errors.Is(All(err), db) {
			t.Errorf("lost database error: %v", err)
		}
	}
	if err := All(errors.Join(a, b)); err.Error() != "one; two" {
		t.Error(err)
	}
}
