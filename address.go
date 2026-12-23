package veto

import (
	"net/netip"
	"net/url"
	"slices"
	"strings"
)

// HTTPS returns a rule that accepts absolute https URLs with a host and no
// user info, of at most 2048 bytes. It also accepts such http URLs when one
// of plain accepts their host, which is passed without port or brackets:
//
//	veto.HTTPS()                              // https only
//	veto.HTTPS(veto.Loopback)                 // and http://localhost:8080, http://127.0.0.1
//	veto.HTTPS(veto.Loopback, veto.Localhost) // and http://ward.localhost
//
// To accept http everywhere, such as behind an allow_http setting, use [URL].
// The rule reads the text of the URL alone and resolves no name, so it does
// not keep an https URL away from private addresses.
func HTTPS(plain ...func(host string) bool) Rule[string] {
	plain = slices.Clone(plain)
	message := "must be an absolute https URL"
	if len(plain) > 0 {
		message += ", or http on a permitted local host"
	}
	return func(s string) error {
		if len(s) <= maxURLBytes {
			u, err := url.Parse(s)
			if err == nil && u.Hostname() != "" && u.User == nil &&
				(u.Scheme == "https" || u.Scheme == "http" &&
					slices.ContainsFunc(plain, func(ok func(string) bool) bool { return ok(u.Hostname()) })) {
				return nil
			}
		}
		return violation("HTTPS", message)
	}
}

// Loopback reports whether host is "localhost" or a loopback IP address, such
// as 127.0.0.1 or ::1. It takes a host without port or brackets, as
// [url.URL.Hostname] returns it, and compares names exactly: "LOCALHOST",
// "localhost." and "app.localhost" are not loopback, and neither is an
// address with a zone. See [Localhost] for subdomains.
func Loopback(host string) bool {
	if host == "localhost" {
		return true
	}
	ip, err := netip.ParseAddr(host)
	return err == nil && ip.Zone() == "" && ip.IsLoopback()
}

// Localhost reports whether host is "localhost" or a name under it, such as
// "ward.localhost", which RFC 6761 reserves for loopback. Not every resolver
// follows the RFC, so pass it to [HTTPS] only where such names are expected.
// An IP address is no name: the zone of one, as in "2001:db8::1%x.localhost",
// does not make it local.
func Localhost(host string) bool {
	return host == "localhost" || strings.HasSuffix(host, ".localhost") && !strings.ContainsAny(host, ":%")
}
