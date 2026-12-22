package veto

import (
	"errors"
	"fmt"
	"strings"
)

// Collector collects the violations of a Validate method that checks many
// settings with ordinary statements, where a single [All] would not fit:
//
//	func (c *Config) Validate() error {
//		var problems veto.Collector
//		if len(c.Apps) == 0 {
//			problems.Addf("apps", "must list at least one app")
//		}
//		problems.Check("auth.jwks", c.Auth.JWKS.Validate())
//		return problems.Err()
//	}
//
// Like All, it keeps the first 100 violations and counts the others in
// [Error.Omitted]. The zero value is ready to use. A Collector is not safe
// for concurrent use.
type Collector struct{ err Error }

// invalidReason is the reason of a violation that names none of its own.
const invalidReason = "INVALID"

// Add reports that field is invalid, with a stable reason and a message. Like
// [Fail], it panics for an empty message or an invalid reason code.
func (c *Collector) Add(field, reason, message string) {
	if !validReason(reason, message) {
		panic("veto: Collector.Add requires a 2–63 character UPPER_SNAKE_CASE reason and a nonempty message")
	}
	c.add(Violation{Field: field, Reason: reason, Message: message})
}

// Addf reports that field is invalid, with the reason "INVALID" and a
// formatted message, for settings whose reasons no program reads.
func (c *Collector) Addf(field, format string, args ...any) {
	c.add(Violation{Field: field, Reason: invalidReason, Message: fmt.Sprintf(format, args...)})
}

// Check reports err, the result of checking field, and does nothing when it
// is nil. The violations of an [Error] keep their reasons and are placed
// under field, as [Field] places them. The errors that [errors.Join] joined
// are reported one by one. An error with a Field() string method, such as
// one from another library's Validate, is reported under that field within
// field, by the message of the error it wraps, if any. Any other error is
// reported under field by its message, with the reason "INVALID".
func (c *Collector) Check(field string, err error) {
	if err == nil {
		return
	}
	if e, ok := asViolation(err); ok {
		c.err.add(field, e)
		return
	}
	if parts := joined(err); parts != nil {
		for _, part := range parts {
			c.Check(field, part)
		}
		return
	}
	if f, ok := err.(interface{ Field() string }); ok {
		field = joinPath(field, f.Field())
		if cause := errors.Unwrap(err); cause != nil {
			c.Check(field, cause)
			return
		}
	}
	c.add(Violation{Field: field, Reason: invalidReason, Message: err.Error()})
}

// Err returns the violations as an *[Error], or nil when there are none.
func (c *Collector) Err() error { return c.err.result() }

func (c *Collector) add(v Violation) { c.err.add("", &Error{Violations: []Violation{v}}) }

// joined returns the errors that errors.Join joined in err. It returns nil
// for one that fmt.Errorf made with several %w verbs, whose own text would
// be lost.
func joined(err error) []error {
	multi, ok := err.(interface{ Unwrap() []error })
	if !ok {
		return nil
	}
	parts := multi.Unwrap()
	texts := make([]string, len(parts))
	for i, part := range parts {
		texts[i] = part.Error()
	}
	if strings.Join(texts, "\n") != err.Error() {
		return nil
	}
	return parts
}
