<img align="right" src="https://images.luminyra.dev/luminyra/github/veto/logo-v5.webp" alt="An inspection slip with field corrections and a pencil." width="96" height="96">

# veto

veto validates requests and configuration with ordinary Go functions. Use
`Field` to name a value, `Each` to check slices, and `All` to report their
violations together. Rules use the standard library and can be shared across
goroutines.

<p align="center"><img src="https://images.luminyra.dev/luminyra/github/veto/cover-v4.webp" alt="A validator marks one form with a cross and another with a check." width="640"></p>

```sh
go get github.com/luminyra/veto
```

Joined validation errors contribute all violations in order. A join containing a non-validation error is returned intact. `Match` captures the pattern at construction time.

## Validate a gRPC request

Add a `Validate() error` method in the package containing the generated
request. The generated getters also work on nil messages. The service
runs the usual authentication and other interceptors before validation.

```go
// iam/api/v1/validate.go
package iamv1

import (
	"regexp"

	"github.com/luminyra/veto"
)

var (
	userName   = veto.MaxRunes(64)
	roleNames  = veto.OneOf("admin", "member", "viewer")
	zipPattern = regexp.MustCompile(`^[0-9]{5}$`)
)

func (r *CreateUserRequest) Validate() error {
	return veto.All(
		veto.Field("name", r.GetName(), veto.Required, userName, veto.Printable),
		veto.Field("email", r.GetEmail(), veto.Required, veto.Email),
		veto.Field("roles", r.GetRoles(), veto.NotEmpty, veto.Unique, veto.MaxItems[string](10)),
		veto.Each("roles", r.GetRoles(), roleNames),
		veto.Field("page_size", r.GetPageSize(), veto.Between[int32](0, 100)),
		veto.Field("address", r.GetAddress(), (*Address).Validate), // nested: address.city
		veto.When(r.GetMethod() == Method_PASSWORD,
			veto.Field("password", r.GetPassword(), veto.Required, veto.MinRunes(12))),
	)
}

func (a *Address) Validate() error {
	return veto.All(
		veto.Field("city", a.GetCity(), veto.Required),
		veto.Field("zip", a.GetZip(), veto.Match(zipPattern)),
	)
}
```

<p align="center"><a href="https://images.luminyra.dev/luminyra/github/veto/demo-v4.webp"><img src="https://images.luminyra.dev/luminyra/github/veto/demo-v4.webp" alt="An empty name and the email ada@ trigger REQUIRED and EMAIL in one 400 Bad Request response." width="760"></a></p>

With valid roles and address and invalid name and email, the native gRPC
client receives `InvalidArgument` with one `google.rpc.BadRequest`. Its
violations use the proto field names and the stable reasons `REQUIRED` and
`EMAIL`. The REST gateway returns HTTP 400 with the same violations in
`application/problem+json`. A business reason attached with `trans.Reason`
adds an `ErrorInfo` after the `BadRequest`.

## Validate an HTTP request

`trans.ReadJSON` calls the decoded value's `Validate` method. Return the
error to a `trans.Handler` or pass it to `trans.WriteError` for the same
400 response. A custom `Problem` takes precedence over automatic
conversion. Other validation errors go through the ordinary public error
filter.

```go
type signUp struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (s *signUp) Validate() error {
	return veto.All(
		veto.Field("email", s.Email, veto.Required, veto.Email),
		veto.Field("password", s.Password, veto.Required, veto.MinRunes(12)),
	)
}

func handle(w http.ResponseWriter, r *http.Request) error {
	var req signUp
	if err := trans.ReadJSON(r, &req); err != nil { // also runs req.Validate()
		return err // trans.WriteError: 400 with the same body as 4.1
	}
	w.WriteHeader(http.StatusNoContent)
	return nil
}
```

## Validate configuration

`conf.Load` calls each configuration value's `Validate` method after
loading the fields. Use Go field names to match conf's other errors. The
returned joined error retains the original validation error, which
`errors.AsType[*veto.Error]` can find.

```go
type Config struct {
	Issuer string `env:"ISSUER" required:"true"`
	TTL    time.Duration
}

func (c Config) Validate() error {
	return veto.Field("TTL", c.TTL, veto.Between(time.Minute, 24*time.Hour))
}

cfg, err := conf.Load[Config](conf.Env("IAM_"))
```

When a `Validate` method needs loops and branches of its own, collect the
violations in a `Collector`. Its zero value is ready to use, and like `All`
it keeps the first 100 violations and counts the rest in `Omitted`.

```go
func (c Config) Validate() error {
	var problems veto.Collector
	for i, app := range c.Apps {
		if app.ID == "" {
			problems.Add(fmt.Sprintf("apps[%d].id", i), "REQUIRED", "is required")
		}
	}
	if c.Workers > c.Connections {
		problems.Addf("workers", "must be at most connections, %d", c.Connections) // reason INVALID
	}
	problems.Check("issuer", veto.HTTPS(veto.Loopback)(c.Issuer))
	problems.Check("auth.jwks", c.JWKS.Validate()) // auth.jwks.ttl, auth.jwks.min_refresh
	return problems.Err()                          // nil, or *veto.Error
}
```

`Check` takes any error. It places veto violations under the field with
their own reasons, splits `errors.Join`, and names the setting of an error
with a `Field() string` method, as seal, disc and conf return. Any other
error becomes one violation with the reason `INVALID` and its message.

`HTTPS()` accepts only https URLs. Its arguments say on which hosts plain
http is accepted too: `Loopback` for `localhost` and loopback addresses,
`Localhost` for names such as `ward.localhost`, or any `func(string) bool`.
Use `URL` where http is fine everywhere, such as behind an `allow_http`
setting.

## Rules

| Rule | Rejects | Reason |
| --- | --- | --- |
| `Required` | A comparable zero value; a string of spaces passes | `REQUIRED` |
| `NotBlank` | An empty or whitespace-only string | `NOT_BLANK` |
| `NotEmpty` | An empty or nil slice | `REQUIRED` |
| `OneOf` | A value outside the allowed list | `ONE_OF` |
| `Min` | A value below the lower limit | `TOO_SMALL` |
| `Max` | A value above the upper limit | `TOO_LARGE` |
| `Between` | A value outside the inclusive range | `OUT_OF_RANGE` |
| `MinRunes` | A string with too few Unicode code points | `TOO_SHORT` |
| `MaxRunes` | A string with too many Unicode code points | `TOO_LONG` |
| `Match` | A string that fails a regular expression | `INVALID_FORMAT` |
| `Email` | An address outside the supported HTML syntax, or without a dotted domain | `EMAIL` |
| `URL` | Anything outside absolute HTTP(S) URLs without credentials | `URL` |
| `HTTPS` | Anything outside absolute HTTPS URLs without credentials, and HTTP URLs on hosts it is not told to permit | `HTTPS` |
| `UUID` | A value outside the 36-character hexadecimal form with hyphens | `UUID` |
| `Printable` | Invalid UTF-8 or a Unicode control character | `PRINTABLE` |
| `E164` | Anything outside ITU-T E.164 phone numbers (`+` and 2–15 digits) | `E164` |
| `IP` | Anything outside IPv4 and IPv6 addresses without a zone | `IP` |
| `CIDR` | Anything outside IPv4 and IPv6 CIDR prefixes | `CIDR` |
| `Currency` | Anything outside active uppercase ISO 4217 alphabetic codes | `CURRENCY` |
| `Country` | Anything outside officially assigned uppercase ISO 3166-1 alpha-2 codes | `COUNTRY` |
| `Slug` | Empty strings or anything outside lowercase ASCII `[a-z0-9]` with single hyphens | `SLUG` |
| `SemVer` | Anything outside Semantic Versioning 2.0.0 without a leading `v` | `SEMVER` |
| `Luhn` | Fewer than two digits, non-digits, or numbers failing the Luhn check | `LUHN` |
| `JSON` | Anything outside valid RFC 7493 JSON text | `JSON` |
| `Unique` | Duplicate slice items, reported at the first repeated index per value | `DUPLICATE` |
| `MinItems` | Too few items in an unnamed slice | `TOO_FEW` |
| `MaxItems` | Too many items in an unnamed slice | `TOO_MANY` |
| `Items` | Any element that fails the given rules, reported at its index | from the rules |

A custom rule is any `func(T) error`. Return `Fail` with a stable reason
matching `^[A-Z][A-Z0-9_]{0,61}[A-Z0-9]$` and a developer-facing message
that omits the input value. For a rule that is a yes-or-no check, prefer
`NewRule(reason, message, ok)`: it checks the reason when the rule is
created, while `Fail` can only check it once an invalid value arrives.

`Required` rejects only the zero value, so `"   "` passes. Use `NotBlank`,
or trim strings before validating them, when blank input must be rejected. `Items` turns element rules into a slice rule, so
`veto.Field("roles", r.Roles, veto.NotEmpty, veto.Items(roleName))` names
the field once; `Each` remains for checking a slice on its own. Use a closure over the request for a
cross-field rule. Use `Optional` to accept nil pointers.

`Field` stops at the first failed rule for that value. `All` preserves
order and collects up to 100 violations, counting the rest in `Omitted`.
It returns an ordinary error unchanged if it encounters one. `When` takes
an already evaluated error, so use nil-safe getters in its arguments.

Bare generic functions such as `Required`, `Unique`, and `NotEmpty`
infer types from the value. Constructors infer from their own arguments.
Use `Between[int32](0, 100)` for a proto `int32`, since untyped literals
default to `int`. Pass typed proto enum constants to `OneOf` and write
`MaxItems[int64](100)` for a repeated `int64` field. `MinItems` and
`MaxItems` always need the element type, since they have no argument to
infer it from. `Items`, `MinItems` and `MaxItems` are rules for `[]E`, so
convert a named slice type first: `veto.Field("roles", []string(r.Roles),
veto.MaxItems[string](10))` for `type Roles []string`.

## Translate messages

`Violation.Message` is English and stable. `Violation.Params` holds its
variable parts, so a translator can write the sentence again in another
language:

| Reason | Params |
| --- | --- |
| `TOO_SHORT`, `TOO_LONG`, `TOO_FEW`, `TOO_MANY` | `count` (int) |
| `TOO_SMALL` | `min` (string, as in the message) |
| `TOO_LARGE` | `max` (string) |
| `OUT_OF_RANGE` | `min`, `max` (strings) |
| `ONE_OF` | `values` ([]string, at most ten and then `…`) |
| `DUPLICATE` | `index` (int), of the first occurrence |

Other built-in rules have none. A custom rule names its own with
`NewRuleParams` or `FailParams`:

```go
var page = veto.NewRuleParams("MULTIPLE", "must be a multiple of 10",
	map[string]any{"of": 10}, func(n int) bool { return n%10 == 0 })
```

Each violation gets its own copy of the map, so modifying one does not
affect others; a passing value allocates nothing. `github.com/luminyra/glot`
ships translations of the built-in reasons under keys `veto/<REASON>`, and
trans translates violations with them: see glot's README.

## Scope

veto checks input without mutating it. The application owns rules and any
normalization. Validation uses typed functions
without struct tags, reflection, or generated rules from proto
annotations. Map and time.Time comparisons, fp.Option adapters, dove
auto-validation, and splitting a conf error into multiple field errors
are outside this release.

## Benchmarks

Five fields using Required, MaxRunes, OneOf, Each and Email, among other
rules. Apple M4, Go 1.27.3, median of 6 runs.

| Request | ns/op | B/op | allocs/op |
| --- | ---: | ---: | ---: |
| Valid | 47.26 | 0 | 0 |
| Invalid | 326.45 | 1,208 | 21 |
