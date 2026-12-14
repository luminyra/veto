// Package veto validates values in plain Go. A rule is a func(T) error.
// Field applies rules to one value and names it, and All collects the
// results. An *Error lists the violations. The trans modules can render it
// as an HTTP 400 or an InvalidArgument status with BadRequest details, and
// translate the messages with each violation's Params.
//
// # Validate a gRPC request
//
// Add methods in the same package as the generated messages. Use generated
// getters so nested messages can be absent.
//
//	package iamv1
//
//	import (
//		"regexp"
//
//		"github.com/luminyra/veto"
//	)
//
//	var (
//		userName   = veto.MaxRunes(64)
//		roleNames  = veto.OneOf("admin", "member", "viewer")
//		zipPattern = regexp.MustCompile(`^[0-9]{5}$`)
//	)
//
//	func (r *CreateUserRequest) Validate() error {
//		return veto.All(
//			veto.Field("name", r.GetName(), veto.Required, userName, veto.Printable),
//			veto.Field("email", r.GetEmail(), veto.Required, veto.Email),
//			veto.Field("roles", r.GetRoles(), veto.NotEmpty, veto.Unique, veto.MaxItems[string](10)),
//			veto.Each("roles", r.GetRoles(), roleNames),
//			veto.Field("page_size", r.GetPageSize(), veto.Between[int32](0, 100)),
//			veto.Field("address", r.GetAddress(), (*Address).Validate), // nested: address.city
//			veto.When(r.GetMethod() == Method_PASSWORD,
//				veto.Field("password", r.GetPassword(), veto.Required, veto.MinRunes(12))),
//		)
//	}
//
//	func (a *Address) Validate() error {
//		return veto.All(
//			veto.Field("city", a.GetCity(), veto.Required),
//			veto.Field("zip", a.GetZip(), veto.Match(zipPattern)),
//		)
//	}
package veto
