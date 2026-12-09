// Package veto validates values in plain Go. A rule is a func(T) error.
// Field applies rules to one value and names it, and All collects the
// results. An *Error lists the violations. The trans modules can render it
// as an HTTP 400 or an InvalidArgument status with BadRequest details.
package veto
