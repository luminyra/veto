package veto

import (
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

// Rule checks a value. It returns nil, a violation from [Fail], an [Error]
// from nested validation, or another error that stops validation unchanged.
type Rule[T any] func(T) error

// Violation is one invalid field.
type Violation struct {
	// Field is the client-facing path, such as "items[2].sku", or empty
	// when the whole value is invalid.
	Field string
	// Reason is a stable UPPER_SNAKE_CASE code, such as "REQUIRED".
	Reason string
	// Message describes the problem. Built-in rules never include the value.
	Message string
	// Params holds the variable parts of Message by name, such as "count"
	// or "min", for a translator. It is nil when the message has none. Each
	// violation has its own map, so modifying it does not affect others.
	Params map[string]any
}

// Error lists violations. [All] and [Each] retain at most 100 violations.
type Error struct {
	Violations []Violation
	// Omitted counts violations beyond the first 100.
	Omitted int
}

// Error joins violations with "; ", using "field message" for named fields.
func (e *Error) Error() string {
	var message strings.Builder
	for i, violation := range e.Violations {
		if i > 0 {
			message.WriteString("; ")
		}
		if violation.Field != "" {
			message.WriteString(violation.Field)
			message.WriteByte(' ')
		}
		message.WriteString(violation.Message)
	}
	if e.Omitted > 0 {
		if len(e.Violations) > 0 {
			message.WriteString("; ")
		}
		message.WriteString("and ")
		message.WriteString(strconv.Itoa(e.Omitted))
		message.WriteString(" more")
	}
	return message.String()
}

// Unwrap returns each violation as an error of its own, followed by one
// that counts the omitted violations, if any. A violation's Error returns
// its message, and its Field method its field, so a caller that does not
// import veto, such as github.com/luminyra/conf, can report each one under
// the field it names:
//
//	if f, ok := err.(interface{ Field() string }); ok { ... }
func (e *Error) Unwrap() []error {
	errs := make([]error, 0, len(e.Violations)+1)
	for _, v := range e.Violations {
		errs = append(errs, violationError{v})
	}
	if e.Omitted > 0 {
		errs = append(errs, fmt.Errorf("and %d more", e.Omitted))
	}
	return errs
}

// violationError is one violation as [Error.Unwrap] returns it.
type violationError struct{ v Violation }

func (e violationError) Error() string { return e.v.Message }

// Field returns the path of the invalid field, or "" for the whole value.
func (e violationError) Field() string { return e.v.Field }

var reasonPattern = regexp.MustCompile(`^[A-Z][A-Z0-9_]{0,61}[A-Z0-9]$`)

// Fail creates an unnamed violation for use in a rule. [Field] and [Each]
// add the path. Fail panics for an empty message or an invalid reason code.
// Because a rule calls Fail only for invalid input, a bad reason surfaces
// only then; prefer [NewRule], which checks it when the rule is created.
func Fail(reason, message string) error {
	if !validReason(reason, message) {
		panic("veto: Fail requires a 2–63 character UPPER_SNAKE_CASE reason and a nonempty message")
	}
	return violation(reason, message)
}

// NewRule returns a rule that accepts the values for which ok returns true
// and otherwise reports a violation with reason and message, as [Fail]
// does. It checks reason and message when it is called, so a malformed
// reason panics where the rule is defined, typically at package
// initialization, rather than on the first invalid input. NewRule panics
// for an empty message, an invalid reason code or a nil ok.
//
//	var sku = veto.NewRule("SKU", "must be a SKU", func(s string) bool {
//		return strings.HasPrefix(s, "SKU-")
//	})
func NewRule[T any](reason, message string, ok func(T) bool) Rule[T] {
	return NewRuleParams(reason, message, nil, ok)
}

// NewRuleParams is [NewRule] for a message with variable parts, which params
// names for a translator, as in
//
//	var even = veto.NewRuleParams("MULTIPLE", "must be a multiple of 2",
//		map[string]any{"of": 2}, func(n int) bool { return n%2 == 0 })
//
// It copies params, and each violation of the rule gets its own copy.
func NewRuleParams[T any](reason, message string, params map[string]any, ok func(T) bool) Rule[T] {
	if !validReason(reason, message) {
		panic("veto: NewRule requires a 2–63 character UPPER_SNAKE_CASE reason and a nonempty message")
	}
	if ok == nil {
		panic("veto: NewRule requires a predicate")
	}
	params = maps.Clone(params)
	return func(v T) error {
		if ok(v) {
			return nil
		}
		return violationWith(reason, message, params)
	}
}

// FailParams is [Fail] for a message with variable parts, which params names
// for a translator. The violation keeps a copy of params.
func FailParams(reason, message string, params map[string]any) error {
	if !validReason(reason, message) {
		panic("veto: FailParams requires a 2–63 character UPPER_SNAKE_CASE reason and a nonempty message")
	}
	return violationWith(reason, message, params)
}

func validReason(reason, message string) bool {
	return reasonPattern.MatchString(reason) && message != ""
}

func violation(reason, message string) *Error {
	return violationWith(reason, message, nil)
}

// violationWith copies params, so a caller that modifies the Params of one
// violation does not change those of the next.
func violationWith(reason, message string, params map[string]any) *Error {
	return &Error{Violations: []Violation{{Reason: reason, Message: message, Params: maps.Clone(params)}}}
}

// Field runs rules in order, stopping at the first error. It prefixes each
// violation with name, joining a nested "city" to "address" as "address.city".
func Field[T any](name string, v T, rules ...Rule[T]) error {
	err := firstError(v, rules)
	if err == nil {
		return nil
	}
	if e, ok := asViolation(err); ok {
		out := &Error{Violations: slices.Clone(e.Violations), Omitted: e.Omitted}
		for i := range out.Violations {
			out.Violations[i].Field = joinPath(name, out.Violations[i].Field)
		}
		return out
	}
	return err
}

// Check runs rules for a whole value without adding a path.
func Check[T any](v T, rules ...Rule[T]) error { return Field("", v, rules...) }

func firstError[T any](v T, rules []Rule[T]) error {
	for _, rule := range rules {
		if err := rule(v); err != nil {
			return err
		}
	}
	return nil
}

// Each validates every element, reporting violations under name[i].
func Each[S ~[]E, E any](name string, s S, rules ...Rule[E]) error {
	var out Error
	for i, v := range s {
		err := firstError(v, rules)
		if err == nil {
			continue
		}
		e, ok := asViolation(err)
		if !ok {
			return err
		}
		prefix := ""
		if len(out.Violations) < maxViolations && len(e.Violations) > 0 {
			prefix = indexPath(name, i)
		}
		out.add(prefix, e)
	}
	return out.result()
}

// Items returns a rule that validates every element of a slice, like
// [Each], so it composes with other rules in [Field], [Check] and
// [Optional]. Violations are reported under the element's index, which
// Field prefixes with its name, as in "roles[2]":
//
//	veto.Field("roles", r.Roles, veto.NotEmpty, veto.Items(roleName))
//
// Like [MinItems] and [MaxItems], it checks a []E: convert a named slice
// type first, as in []string(r.Roles) for a type Roles []string.
func Items[E any](rules ...Rule[E]) Rule[[]E] {
	rules = slices.Clone(rules)
	return func(s []E) error {
		return Each("", s, rules...)
	}
}

// All collects violations in argument order and skips nil errors. It
// prioritizes other errors, returning the first one unchanged.
func All(errs ...error) error {
	var out Error
	for _, err := range errs {
		if err == nil {
			continue
		}
		e, ok := asViolation(err)
		if !ok {
			return err
		}
		out.add("", e)
	}
	return out.result()
}

const maxViolations = 100

func asViolation(err error) (*Error, bool) {
	for err != nil {
		switch e := err.(type) {
		case *Error:
			return e, e != nil
		case interface{ Unwrap() []error }:
			var merged Error
			for _, part := range e.Unwrap() {
				v, ok := asViolation(part)
				if !ok {
					return nil, false
				}
				merged.add("", v)
			}
			return &merged, len(merged.Violations) > 0 || merged.Omitted > 0
		case interface{ Unwrap() error }:
			err = e.Unwrap()
		default:
			v, ok := errors.AsType[*Error](err)
			return v, ok && v != nil
		}
	}
	return nil, false
}

func (e *Error) add(prefix string, other *Error) {
	count := min(maxViolations-len(e.Violations), len(other.Violations))
	e.Omitted += len(other.Violations) - count + other.Omitted
	for _, v := range other.Violations[:count] {
		v.Field = joinPath(prefix, v.Field)
		e.Violations = append(e.Violations, v)
	}
}

func (e Error) result() error {
	if len(e.Violations) == 0 && e.Omitted == 0 {
		return nil
	}
	return &Error{Violations: e.Violations, Omitted: e.Omitted}
}

// When returns err if cond is true. Go evaluates both arguments before the call.
func When(cond bool, err error) error {
	if cond {
		return err
	}
	return nil
}

// Optional validates the pointed-to value and accepts a nil pointer.
func Optional[T any](rules ...Rule[T]) Rule[*T] {
	rules = slices.Clone(rules)
	return func(p *T) error {
		if p == nil {
			return nil
		}
		return Check(*p, rules...)
	}
}
