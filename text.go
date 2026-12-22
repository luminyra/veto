package veto

import (
	"encoding/json/jsontext"
	"net/netip"
	"net/url"
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

// NotBlank rejects empty and whitespace-only strings, as defined by
// [unicode.IsSpace]. Unlike [Required], it rejects strings such as "   ".
func NotBlank(s string) error {
	if strings.TrimSpace(s) == "" {
		return violation("NOT_BLANK", "must not be blank")
	}
	return nil
}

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

const maxURLBytes = 2048

// URL accepts absolute HTTP and HTTPS URLs with a host and no user info.
// It limits the input to 2048 bytes.
func URL(s string) error {
	if len(s) <= maxURLBytes {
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

// E164 accepts international telephone numbers in ITU-T E.164 format:
// a leading '+' followed by 2 to 15 ASCII digits, starting with 1–9.
func E164(s string) error {
	if !validE164(s) {
		return violation("E164", "must be an E.164 phone number")
	}
	return nil
}

func validE164(s string) bool {
	if len(s) < 3 || len(s) > 16 || s[0] != '+' || s[1] < '1' || s[1] > '9' {
		return false
	}
	for i := 2; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

// IP accepts IPv4 and IPv6 addresses without a zone identifier.
func IP(s string) error {
	if !strings.ContainsRune(s, '%') {
		if _, err := netip.ParseAddr(s); err == nil {
			return nil
		}
	}
	return violation("IP", "must be an IP address")
}

// CIDR accepts IPv4 and IPv6 prefixes in CIDR notation.
func CIDR(s string) error {
	if _, err := netip.ParsePrefix(s); err == nil {
		return nil
	}
	return violation("CIDR", "must be a CIDR prefix")
}

// Slug accepts non-empty lowercase ASCII slugs made of letters and digits
// separated by single hyphens, with no leading or trailing hyphen.
func Slug(s string) error {
	if !validSlug(s) {
		return violation("SLUG", "must be a lowercase slug")
	}
	return nil
}

func validSlug(s string) bool {
	if s == "" || s[0] == '-' || s[len(s)-1] == '-' {
		return false
	}
	prevHyphen := false
	for i := range len(s) {
		c := s[i]
		if c == '-' {
			if prevHyphen {
				return false
			}
			prevHyphen = true
			continue
		}
		if !(c >= 'a' && c <= 'z' || c >= '0' && c <= '9') {
			return false
		}
		prevHyphen = false
	}
	return true
}

// SemVer accepts Semantic Versioning 2.0.0 strings without a leading "v".
func SemVer(s string) error {
	if !validSemVer(s) {
		return violation("SEMVER", "must be a semantic version")
	}
	return nil
}

func validSemVer(s string) bool {
	coreAndPre, build, hasBuild := strings.Cut(s, "+")
	if hasBuild && !validSemVerBuild(build) {
		return false
	}
	core, pre, hasPre := strings.Cut(coreAndPre, "-")
	if hasPre && !validSemVerPre(pre) {
		return false
	}
	major, rest, ok := strings.Cut(core, ".")
	if !ok {
		return false
	}
	minor, patch, ok := strings.Cut(rest, ".")
	if !ok {
		return false
	}
	return validSemVerNum(major) && validSemVerNum(minor) && validSemVerNum(patch)
}

func validSemVerNum(s string) bool {
	if s == "" || len(s) > 1 && s[0] == '0' {
		return false
	}
	for i := range len(s) {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
	}
	return true
}

func validSemVerPre(s string) bool {
	for id := range strings.SplitSeq(s, ".") {
		if id == "" {
			return false
		}
		numeric := true
		for i := range len(id) {
			c := id[i]
			if c >= '0' && c <= '9' {
				continue
			}
			numeric = false
			if c != '-' && !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z') {
				return false
			}
		}
		if numeric && len(id) > 1 && id[0] == '0' {
			return false
		}
	}
	return true
}

func validSemVerBuild(s string) bool {
	for id := range strings.SplitSeq(s, ".") {
		if id == "" {
			return false
		}
		for i := range len(id) {
			if c := id[i]; c != '-' && !alnum(c) {
				return false
			}
		}
	}
	return true
}

// Luhn accepts strings of at least two ASCII digits that pass the Luhn
// check-digit algorithm. Strip formatting such as spaces or hyphens before
// validating.
func Luhn(s string) error {
	if !validLuhn(s) {
		return violation("LUHN", "must pass the Luhn check")
	}
	return nil
}

func validLuhn(s string) bool {
	if len(s) < 2 {
		return false
	}
	sum := 0
	double := false
	for i := len(s) - 1; i >= 0; i-- {
		c := s[i]
		if c < '0' || c > '9' {
			return false
		}
		d := int(c - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return sum%10 == 0
}

// JSON accepts valid JSON text according to RFC 7493: valid UTF-8,
// well-formed escape sequences, and unique object member names.
func JSON(s string) error {
	if jsontext.Value(s).IsValid() {
		return nil
	}
	return violation("JSON", "must be valid JSON")
}
