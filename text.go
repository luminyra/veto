package veto

import (
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// MinRunes accepts strings with at least n Unicode code points. It panics
// for a negative n.
func MinRunes(n int) Rule[string] {
	message := countMessage("must be at least ", n, "character")
	params := map[string]any{"count": n}
	return func(s string) error {
		if utf8.RuneCountInString(s) < n {
			return violationWith("TOO_SHORT", message, params)
		}
		return nil
	}
}

// MaxRunes accepts strings with at most n Unicode code points. It panics
// for a negative n.
func MaxRunes(n int) Rule[string] {
	message := countMessage("must be at most ", n, "character")
	params := map[string]any{"count": n}
	return func(s string) error {
		if utf8.RuneCountInString(s) > n {
			return violationWith("TOO_LONG", message, params)
		}
		return nil
	}
}

// Match accepts strings matching re. It panics if re is nil.
func Match(re *regexp.Regexp) Rule[string] {
	if re == nil {
		panic("veto: Match requires a regular expression")
	}
	pattern := re.Copy()
	return func(s string) error {
		if !pattern.MatchString(s) {
			return violation("INVALID_FORMAT", "has an invalid format")
		}
		return nil
	}
}

// Email accepts an HTML email address with a dotted domain, a local part of
// at most 64 bytes and a total length of at most 254 bytes.
func Email(s string) error {
	if !validEmail(s) {
		return violation("EMAIL", "must be an email address")
	}
	return nil
}

func validEmail(s string) bool {
	if len(s) > 254 {
		return false
	}
	local, domain, found := strings.Cut(s, "@")
	if !found || len(local) == 0 || len(local) > 64 {
		return false
	}
	for i := range len(local) {
		c := local[i]
		if !alnum(c) && !strings.ContainsRune(".!#$%&'*+/=?^_`{|}~-", rune(c)) {
			return false
		}
	}
	if !strings.Contains(domain, ".") {
		return false
	}
	for label := range strings.SplitSeq(domain, ".") {
		if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
			return false
		}
		for i := range len(label) {
			if c := label[i]; c != '-' && !alnum(c) {
				return false
			}
		}
	}
	return true
}

func alnum(c byte) bool {
	return c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9'
}

// URL accepts absolute HTTP and HTTPS URLs with a host and no user info.
// It limits the input to 2048 bytes.
func URL(s string) error {
	if len(s) <= 2048 {
		if u, err := url.Parse(s); err == nil && (u.Scheme == "http" || u.Scheme == "https") && u.Host != "" && u.User == nil {
			return nil
		}
	}
	return violation("URL", "must be an absolute http or https URL")
}

// UUID accepts the hyphenated UUID format without imposing a version.
func UUID(s string) error {
	if !validUUID(s) {
		return violation("UUID", "must be a UUID")
	}
	return nil
}

func validUUID(s string) bool {
	if len(s) != 36 {
		return false
	}
	for i := range len(s) {
		c := s[i]
		switch i {
		case 8, 13, 18, 23:
			if c != '-' {
				return false
			}
		default:
			if !(c >= '0' && c <= '9' || c|32 >= 'a' && c|32 <= 'f') {
				return false
			}
		}
	}
	return true
}

// Printable accepts valid UTF-8 with no control characters.
func Printable(s string) error {
	if utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl) {
		return nil
	}
	return violation("PRINTABLE", "must not contain control characters")
}
