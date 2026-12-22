package veto_test

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/luminyra/veto"
)

func Example() {
	err := veto.All(
		veto.Field("name", "", veto.Required, veto.MaxRunes(64)),
		veto.Field("email", "ada@", veto.Required, veto.Email),
	)
	fmt.Println(err)
	// Output: name is required; email must be an email address
}

func ExampleRule() {
	var slug veto.Rule[string] = func(s string) error {
		if s != "workshop" {
			return veto.Fail("SLUG", "must identify the workshop tenant")
		}
		return nil
	}
	fmt.Println(veto.Field("tenant", "other", slug))
	// Output: tenant must identify the workshop tenant
}

func ExampleViolation() {
	err := &veto.Error{Violations: []veto.Violation{
		{Field: "email", Reason: "EMAIL", Message: "must be an email address"},
	}}
	for _, violation := range err.Violations {
		fmt.Println(violation.Field, violation.Reason)
	}
	// Output: email EMAIL
}

func ExampleError() {
	err := &veto.Error{Violations: []veto.Violation{
		{Field: "name", Reason: "REQUIRED", Message: "is required"},
	}, Omitted: 2}
	fmt.Println(err)
	// Output: name is required; and 2 more
}

func ExampleError_Error() {
	err := &veto.Error{Violations: []veto.Violation{
		{Field: "name", Reason: "REQUIRED", Message: "is required"},
		{Field: "email", Reason: "EMAIL", Message: "must be an email address"},
	}}
	fmt.Println(err.Error())
	// Output: name is required; email must be an email address
}

func ExampleFail() {
	fmt.Println(veto.Fail("BEFORE_START", "must be after start_time"))
	// Output: must be after start_time
}

func ExampleField() {
	fmt.Println(veto.Field("email", "", veto.Required, veto.Email))
	// Output: email is required
}

func ExampleCheck() {
	fmt.Println(veto.Check("", veto.Required))
	// Output: is required
}

func ExampleEach() {
	type Roles []string
	roles := Roles{"viewer", "owner"}
	fmt.Println(veto.Each("roles", roles, veto.OneOf("admin", "viewer")))
	// Output: roles[1] must be one of admin, viewer
}

func ExampleAll() {
	fmt.Println(veto.All(
		veto.Field("name", "", veto.Required),
		nil,
		veto.Field("email", "ada@", veto.Email),
	))
	// Output: name is required; email must be an email address
}

func ExampleWhen() {
	method, password := "password", ""
	fmt.Println(veto.When(method == "password",
		veto.Field("password", password, veto.Required)))
	// Output: password is required
}

func ExampleOptional() {
	email := "ada@"
	fmt.Println(veto.Field("email", &email, veto.Optional(veto.Email)))
	var displayName *string
	fmt.Println(veto.Field("display_name", displayName, veto.Optional(veto.MaxRunes(32))))
	// Output:
	// email must be an email address
	// <nil>
}

func ExampleRequired() {
	fmt.Println(veto.Required(false))
	// Output: is required
}

func ExampleOneOf() {
	fmt.Println(veto.Check("owner", veto.OneOf("admin", "viewer")))
	// Output: must be one of admin, viewer
}

func ExampleMin() {
	fmt.Println(veto.Check(0, veto.Min(1)))
	// Output: must be at least 1
}

func ExampleMax() {
	fmt.Println(veto.Check(101, veto.Max(100)))
	// Output: must be at most 100
}

func ExampleBetween() {
	var pageSize int32 = 101
	fmt.Println(veto.Field("page_size", pageSize, veto.Between[int32](0, 100)))
	// Output: page_size must be between 0 and 100
}

func ExampleMinRunes() {
	fmt.Println(veto.Check("好", veto.MinRunes(2)))
	// Output: must be at least 2 characters
}

func ExampleMaxRunes() {
	fmt.Println(veto.Check("你好", veto.MaxRunes(1)))
	// Output: must be at most 1 character
}

func ExampleMatch() {
	postalCode := regexp.MustCompile(`^[0-9]{5}$`)
	fmt.Println(veto.Check("abc", veto.Match(postalCode)))
	// Output: has an invalid format
}

func ExampleEmail() {
	fmt.Println(veto.Email("ada@"))
	// Output: must be an email address
}

func ExampleURL() {
	fmt.Println(veto.URL("https://example.com/callback"))
	// Output: <nil>
}

func ExampleUUID() {
	fmt.Println(veto.UUID("00112233-4455-6677-8899-aabbccddeeff"))
	// Output: <nil>
}

func ExamplePrintable() {
	fmt.Println(veto.Printable("Ada\n"))
	// Output: must not contain control characters
}

func ExampleNotBlank() {
	fmt.Println(veto.Field("name", "   ", veto.NotBlank))
	// Output: name must not be blank
}

func ExampleE164() {
	fmt.Println(veto.E164("+14155552671"))
	fmt.Println(veto.E164("415-555-2671"))
	// Output:
	// <nil>
	// must be an E.164 phone number
}

func ExampleIP() {
	fmt.Println(veto.IP("2001:db8::1"))
	fmt.Println(veto.IP("192.0.2.1:80"))
	// Output:
	// <nil>
	// must be an IP address
}

func ExampleCIDR() {
	fmt.Println(veto.CIDR("10.0.0.0/8"))
	fmt.Println(veto.CIDR("10.0.0.1"))
	// Output:
	// <nil>
	// must be a CIDR prefix
}

func ExampleCurrency() {
	fmt.Println(veto.Currency("USD"))
	fmt.Println(veto.Currency("usd"))
	// Output:
	// <nil>
	// must be an ISO 4217 currency code
}

func ExampleCountry() {
	fmt.Println(veto.Country("JP"))
	fmt.Println(veto.Country("USA"))
	// Output:
	// <nil>
	// must be an ISO 3166-1 alpha-2 country code
}

func ExampleSlug() {
	fmt.Println(veto.Slug("hello-world"))
	fmt.Println(veto.Slug("Hello_World"))
	// Output:
	// <nil>
	// must be a lowercase slug
}

func ExampleSemVer() {
	fmt.Println(veto.SemVer("1.2.3-beta.1+build.4"))
	fmt.Println(veto.SemVer("v1.2.3"))
	// Output:
	// <nil>
	// must be a semantic version
}

func ExampleLuhn() {
	fmt.Println(veto.Luhn("79927398713"))
	fmt.Println(veto.Luhn("79927398714"))
	// Output:
	// <nil>
	// must pass the Luhn check
}

func ExampleJSON() {
	fmt.Println(veto.JSON(`{"ok":true}`))
	fmt.Println(veto.JSON(`{ok:true}`))
	// Output:
	// <nil>
	// must be valid JSON
}

func ExampleNotEmpty() {
	type Roles []string
	fmt.Println(veto.Field("roles", Roles(nil), veto.NotEmpty))
	// Output: roles is required
}

func ExampleUnique() {
	type Roles []string
	fmt.Println(veto.Field("roles", Roles{"admin", "viewer", "admin"}, veto.Unique))
	// Output: roles[2] duplicates the item at index 0
}

func ExampleMaxItems() {
	fmt.Println(veto.Field("ids", []int64{1, 2, 3}, veto.MaxItems[int64](2)))
	// Output: ids must have at most 2 items
}

type address struct {
	city string
}

func (a *address) Validate() error {
	return veto.Field("city", a.city, veto.Required)
}

type createUserRequest struct {
	name, email string
	roles       []string
	address     *address
}

var nameLength = veto.MaxRunes(64)
var roleNames = veto.OneOf("admin", "member", "viewer")

func (r *createUserRequest) Validate() error {
	return veto.All(
		veto.Field("name", r.name, veto.Required, nameLength, veto.Printable),
		veto.Field("email", r.email, veto.Required, veto.Email),
		veto.Field("roles", r.roles, veto.NotEmpty, veto.Unique, veto.MaxItems[string](10)),
		veto.Each("roles", r.roles, roleNames),
		veto.Field("address", r.address, veto.Required, (*address).Validate),
	)
}

func Example_grpc() {
	req := &createUserRequest{
		email:   "ada@",
		roles:   []string{"viewer"},
		address: &address{city: "Paris"},
	}
	// The RPC interceptor calls this same method before the handler.
	fmt.Println(req.Validate())
	// Output: name is required; email must be an email address
}

type config struct {
	Issuer string
	TTL    time.Duration
}

func (c config) Validate() error {
	return veto.All(
		veto.Field("Issuer", c.Issuer, veto.Required, veto.URL),
		veto.Field("TTL", c.TTL, veto.Between(time.Minute, 24*time.Hour)),
	)
}

func Example_conf() {
	cfg := config{Issuer: "https://issuer.example.com", TTL: 2 * time.Second}
	// conf.Load calls this method after it loads the fields.
	fmt.Println(cfg.Validate())
	// Output: TTL must be between 1m and 24h
}

func Example_crossField() {
	start, end := time.Unix(10, 0), time.Unix(5, 0)
	fmt.Println(veto.Field("end_time", end, func(value time.Time) error {
		if !value.After(start) {
			return veto.Fail("BEFORE_START", "must be after start_time")
		}
		return nil
	}))
	// Output: end_time must be after start_time
}

// NewRuleParams names the variable parts of a message in params. A
// translator fills them in from Violation.Params, which the rule shares
// among its violations, so the reader must not change it.
func ExampleNewRuleParams() {
	even := veto.NewRuleParams("MULTIPLE", "must be a multiple of 2",
		map[string]any{"of": 2}, func(n int) bool { return n%2 == 0 })
	err := veto.Field("count", 7, even)
	if verr, ok := errors.AsType[*veto.Error](err); ok {
		v := verr.Violations[0]
		fmt.Println(v.Field, v.Reason, v.Message)
		fmt.Println(v.Params["of"], v.Params)
	}
	// Output:
	// count MULTIPLE must be a multiple of 2
	// 2 map[of:2]
}

// listen is a configuration whose Validate method reports every problem.
type listen struct {
	Apps   []string
	Issuer string
	TTL    time.Duration
}

func (l listen) Validate() error {
	var problems veto.Collector
	if len(l.Apps) == 0 {
		problems.Addf("apps", "must list at least one app")
	}
	for i, app := range l.Apps {
		if app == "" {
			problems.Add(fmt.Sprintf("apps[%d]", i), "REQUIRED", "must not be empty")
		}
	}
	problems.Check("issuer", veto.HTTPS(veto.Loopback)(l.Issuer))
	problems.Check("ttl", veto.Min(time.Minute)(l.TTL))
	return problems.Err()
}

func ExampleCollector() {
	err := listen{Apps: []string{"web", ""}, Issuer: "http://auth.example.com", TTL: time.Second}.Validate()
	for _, v := range err.(*veto.Error).Violations {
		fmt.Println(v.Field, v.Reason, v.Message)
	}
	// Output:
	// apps[1] REQUIRED must not be empty
	// issuer HTTPS must be an absolute https URL, or http on a permitted local host
	// ttl TOO_SMALL must be at least 1m
}

func ExampleHTTPS() {
	rule := veto.HTTPS(veto.Loopback)
	fmt.Println(rule("https://auth.example.com"))
	fmt.Println(rule("http://127.0.0.1:8080"))
	fmt.Println(rule("http://auth.example.com"))
	fmt.Println(veto.HTTPS(veto.Loopback, veto.Localhost)("http://ward.localhost"))
	// Output:
	// <nil>
	// <nil>
	// must be an absolute https URL, or http on a permitted local host
	// <nil>
}

func ExampleLoopback() {
	fmt.Println(veto.Loopback("localhost"), veto.Loopback("::1"), veto.Loopback("app.localhost"))
	// Output: true true false
}

func ExampleLocalhost() {
	fmt.Println(veto.Localhost("app.localhost"), veto.Localhost("localhost.example.com"))
	// Output: true false
}
