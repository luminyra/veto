package veto

import (
	"errors"
	"fmt"
	"maps"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestRequiredAndOrderedRules(t *testing.T) {
	for _, tc := range []struct {
		name            string
		err             error
		reason, message string
	}{
		{"empty", Required(""), "REQUIRED", "is required"},
		{"zero", Required(0), "REQUIRED", "is required"},
		{"false", Required(false), "REQUIRED", "is required"},
		{"nil pointer", Required((*int)(nil)), "REQUIRED", "is required"},
		{"under", Min(5)(4), "TOO_SMALL", "must be at least 5"},
		{"over", Max(5)(6), "TOO_LARGE", "must be at most 5"},
		{"before", Between[int32](1, 3)(0), "OUT_OF_RANGE", "must be between 1 and 3"},
		{"after", Between(1, 3)(4), "OUT_OF_RANGE", "must be between 1 and 3"},
		{"duration", Between(time.Minute, time.Hour)(time.Second), "OUT_OF_RANGE", "must be between 1m and 1h"},
		{"choice", OneOf("admin", "viewer")("secret"), "ONE_OF", "must be one of admin, viewer"},
		{"truncate", OneOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)(0), "ONE_OF", "must be one of 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, …"},
	} {
		t.Run(tc.name, func(t *testing.T) { expectError(t, tc.err, 0, at("", tc.reason, tc.message)) })
	}
	for _, err := range []error{
		Required("ok"), Required(1), Required(true), Required(new(int)),
		Min(5)(5), Min(5)(6), Max(5)(5), Max(5)(4),
		Between(1, 3)(1), Between(1, 3)(3), Between(1, 1)(1),
		OneOf(1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11)(11),
	} {
		if err != nil {
			t.Fatal(err)
		}
	}
	allowed := []string{"admin"}
	rule := OneOf(allowed...)
	allowed[0] = "viewer"
	if rule("admin") != nil {
		t.Fatal("changing constructor input changed the rule")
	}
	expectError(t, rule("viewer"), 0, at("", "ONE_OF", "must be one of admin"))
}

func TestTextRules(t *testing.T) {
	for _, tc := range []struct {
		rule                       Rule[string]
		good, bad, reason, message string
	}{
		{MinRunes(2), "你好", "好", "TOO_SHORT", "must be at least 2 characters"},
		{MinRunes(1), "好", "", "TOO_SHORT", "must be at least 1 character"},
		{MaxRunes(2), "你好", "你好呀", "TOO_LONG", "must be at most 2 characters"},
		{MaxRunes(1), "好", "你好", "TOO_LONG", "must be at most 1 character"},
		{MaxRunes(0), "", "a", "TOO_LONG", "must be at most 0 characters"},
		{Match(regexp.MustCompile(`^[0-9]{5}$`)), "12345", "abc", "INVALID_FORMAT", "has an invalid format"},
		{Printable, "你好 Ada", "bad\n", "PRINTABLE", "must not contain control characters"},
		{Printable, "", "bad\t", "PRINTABLE", "must not contain control characters"},
		{Printable, "ok", "\xff", "PRINTABLE", "must not contain control characters"},
	} {
		if err := tc.rule(tc.good); err != nil {
			t.Fatal(err)
		}
		expectError(t, tc.rule(tc.bad), 0, at("", tc.reason, tc.message))
	}
	re := regexp.MustCompile("^x$")
	rule := Match(re)
	if err := re.UnmarshalText([]byte("^y$")); err != nil {
		t.Fatal(err)
	}
	if rule("x") != nil || rule("y") == nil {
		t.Fatal("changing the regexp after construction changed the rule")
	}
}

func TestEmail(t *testing.T) {
	domain := strings.Repeat("a", 63) + "." + strings.Repeat("b", 63) + "." + strings.Repeat("c", 61)
	for _, email := range []string{"ada@example.com", "a.b+tag@mail.example.co", "A.!#$%&'*+/=?^_`{|}~-@t-0.Example", strings.Repeat("x", 64) + "@" + domain} {
		if err := Email(email); err != nil {
			t.Errorf("%q: %v", email, err)
		}
	}
	for _, email := range []string{
		"", "ada@", "@example.com", "Ada <ada@example.com>", " ada@example.com",
		"ada@localhost", "ada@example.com.", "ada@-example.com", "ada@example-.com",
		"ada@example..com", "ada@@example.com", "ada@exámple.com", "a d@example.com",
		"á@example.com", "ada@" + strings.Repeat("x", 64) + ".com",
		strings.Repeat("x", 65) + "@example.com", strings.Repeat("x", 64) + "@" + domain + "d",
	} {
		expectError(t, Email(email), 0, at("", "EMAIL", "must be an email address"))
	}
}

func TestURL(t *testing.T) {
	base := "https://example.com/"
	for _, url := range []string{base + "cb?x=1", "http://localhost:8080/", "HTTPS://example.com", base + strings.Repeat("x", 2048-len(base))} {
		if err := URL(url); err != nil {
			t.Error(err)
		}
	}
	for _, url := range []string{"example.com", "/path", "ftp://example.com", "https://user:pw@example.com", "https://", "https://%", base + strings.Repeat("x", 2049-len(base))} {
		expectError(t, URL(url), 0, at("", "URL", "must be an absolute http or https URL"))
	}
}

func TestUUID(t *testing.T) {
	for _, uuid := range []string{"00112233-4455-6677-8899-AaBbCcDDEeFf", "00000000-0000-0000-0000-000000000000"} {
		if err := UUID(uuid); err != nil {
			t.Error(err)
		}
	}
	for _, uuid := range []string{"00112233445566778899aabbccddeeff", "{00112233-4455-6677-8899-aabbccddeeff}", "0112233-4455-6677-8899-aabbccddeeff", "00112233-4455-6677-8899-aabbccddeefg", "0011223304455-6677-8899-aabbccddeeff"} {
		expectError(t, UUID(uuid), 0, at("", "UUID", "must be a UUID"))
	}
}

func TestSliceRules(t *testing.T) {
	type Roles []string
	if NotEmpty(Roles{"admin"}) != nil || Unique(Roles{}) != nil || Unique(Roles{"admin", "viewer"}) != nil ||
		MaxItems[int](0)(nil) != nil || MaxItems[int](1)([]int{7}) != nil {
		t.Fatal("a valid slice was rejected")
	}
	expectError(t, NotEmpty(Roles(nil)), 0, at("", "REQUIRED", "is required"))
	expectError(t, MaxItems[int](1)([]int{1, 2}), 0, at("", "TOO_MANY", "must have at most 1 item"))
	expectError(t, MaxItems[int](2)([]int{1, 2, 3}), 0, at("", "TOO_MANY", "must have at most 2 items"))
	if MinItems[int](0)(nil) != nil || MinItems[int](2)([]int{1, 2}) != nil {
		t.Fatal("MinItems rejected a slice that is long enough")
	}
	expectError(t, MinItems[int](1)(nil), 0, at("", "TOO_FEW", "must have at least 1 item"))
	expectError(t, Field("tags", []string{"a"}, MinItems[string](2)), 0, at("tags", "TOO_FEW", "must have at least 2 items"))
	short := Roles{"admin", "member", "viewer", "admin", "member", "admin", "member"}
	long := slices.Clone(short)
	for i := len(long); i < 17; i++ {
		long = append(long, fmt.Sprint(i))
	}
	for _, in := range []Roles{short, long} {
		expectError(t, Field("roles", in, Unique), 0,
			at("roles[3]", "DUPLICATE", "duplicates the item at index 0"),
			at("roles[4]", "DUPLICATE", "duplicates the item at index 1"))
	}
	var many []int
	for i := range 103 {
		many = append(many, i, i)
	}
	e, ok := errors.AsType[*Error](Unique(many))
	if !ok || e.Omitted != 3 || len(e.Violations) != 100 || e.Violations[99].Field != "[199]" {
		t.Fatal(e)
	}
}

func TestInvalidConstructors(t *testing.T) {
	for _, fn := range []func(){
		func() { _ = MinRunes(-1) }, func() { _ = MaxRunes(-1) },
		func() { _ = MaxItems[int](-1) }, func() { _ = MinItems[int](-1) }, func() { _ = Between(2, 1) },
		func() { _ = OneOf[string]() }, func() { _ = Match(nil) },
	} {
		expectPanic(t, fn)
	}
}

func TestRequiredAcceptsBlankString(t *testing.T) {
	// Documented: Required rejects only the zero value.
	if Required("   ") != nil {
		t.Fatal("Required rejected a blank string")
	}
}

func TestRequiredStopsEmail(t *testing.T) {
	expectError(t, Field("email", "", Required, Email), 0, at("email", "REQUIRED", "is required"))
}

func TestDurationBounds(t *testing.T) {
	for d, want := range map[time.Duration]string{
		24 * time.Hour:          "must be at most 24h",
		90 * time.Minute:        "must be at most 1h30m",
		time.Minute:             "must be at most 1m",
		90 * time.Second:        "must be at most 1m30s",
		1500 * time.Millisecond: "must be at most 1.5s",
		0:                       "must be at most 0s",
		time.Hour + time.Second: "must be at most 1h0m1s",
	} {
		err := Check(d+1, Max(d))
		if err == nil || err.Error() != want {
			t.Errorf("Max(%v): %v, want %q", d, err, want)
		}
	}
	if err := Check(time.Duration(0), Between(time.Second, time.Minute)); err == nil || err.Error() != "must be between 1s and 1m" {
		t.Errorf("Between: %v", err)
	}
}

func TestOrderedRulesRejectNaN(t *testing.T) {
	nan := math.NaN()
	for name, err := range map[string]error{
		"Min":     Check(nan, Min(0.0)),
		"Max":     Check(nan, Max(1.0)),
		"Between": Check(nan, Between(0.0, 1.0)),
	} {
		if err == nil {
			t.Errorf("%s accepted NaN", name)
		}
	}
}

func TestParams(t *testing.T) {
	even := NewRuleParams("MULTIPLE", "must be a multiple of 2", map[string]any{"of": 2},
		func(n int) bool { return n%2 == 0 })
	many := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11}
	for _, tc := range []struct {
		err  error
		want map[string]any
	}{
		{MinRunes(2)("a"), map[string]any{"count": 2}},
		{MaxRunes(1)("ab"), map[string]any{"count": 1}},
		{MinItems[int](1)(nil), map[string]any{"count": 1}},
		{MaxItems[int](0)([]int{1}), map[string]any{"count": 0}},
		{Min(time.Minute)(0), map[string]any{"min": "1m"}},
		{Max(5)(6), map[string]any{"max": "5"}},
		{Between(1, 9)(0), map[string]any{"min": "1", "max": "9"}},
		{OneOf("a", "b")("c"), map[string]any{"values": []string{"a", "b"}}},
		{OneOf(many...)(0), map[string]any{"values": []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "…"}}},
		{Unique([]int{7, 8, 8}), map[string]any{"index": 1}},
		{even(3), map[string]any{"of": 2}},
		{FailParams("MULTIPLE", "must be a multiple of 3", map[string]any{"of": 3}), map[string]any{"of": 3}},
		{Required(""), nil},
		{Fail("INVALID", "failed"), nil},
	} {
		e, ok := errors.AsType[*Error](tc.err)
		if !ok || len(e.Violations) != 1 || !reflect.DeepEqual(e.Violations[0].Params, tc.want) {
			t.Errorf("%v: params %v, want %v", tc.err, e.Violations[0].Params, tc.want)
		}
	}
	if even(2) != nil {
		t.Error("valid value rejected")
	}
	// Params survive the paths that Field, Each and All add.
	err := All(Each("n", []int{1}, even), Field("m", 1, even))
	e, _ := errors.AsType[*Error](err)
	for _, v := range e.Violations {
		if v.Params["of"] != 2 {
			t.Errorf("%s lost its params", v.Field)
		}
	}
	// The rule keeps its own copy.
	source := map[string]any{"of": 2}
	rule := NewRuleParams("MULTIPLE", "m", source, func(int) bool { return false })
	source["of"] = 9
	if e, _ := errors.AsType[*Error](rule(1)); e.Violations[0].Params["of"] != 2 {
		t.Error("params not copied")
	}
	// Each violation has its own map: modifying one leaves the next intact.
	for _, rule := range []Rule[int]{even, Min(5), Max(0), Between(5, 9)} {
		first, _ := errors.AsType[*Error](rule(3))
		want := maps.Clone(first.Violations[0].Params)
		clear(first.Violations[0].Params)
		next, _ := errors.AsType[*Error](rule(3))
		if !reflect.DeepEqual(next.Violations[0].Params, want) {
			t.Errorf("params %v after modifying an earlier violation's, want %v", next.Violations[0].Params, want)
		}
	}
	for _, rule := range []Rule[string]{MinRunes(5), OneOf("a")} {
		first, _ := errors.AsType[*Error](rule("abc"))
		want := maps.Clone(first.Violations[0].Params)
		first.Violations[0].Params["count"] = -1
		next, _ := errors.AsType[*Error](rule("abc"))
		if !reflect.DeepEqual(next.Violations[0].Params, want) {
			t.Errorf("params %v after modifying an earlier violation's, want %v", next.Violations[0].Params, want)
		}
	}
	defer func() {
		if recover() == nil {
			t.Error("FailParams accepted a bad reason")
		}
	}()
	_ = FailParams("bad", "m", nil)
}

func TestPassingAllocations(t *testing.T) {
	minimum, between, runes := Min(1), Between(1, 9), MaxRunes(9)
	if n := testing.AllocsPerRun(100, func() {
		if All(Field("a", 2, minimum), Field("b", 3, between), Field("c", "x", runes)) != nil {
			t.Fatal("invalid")
		}
	}); n != 0 {
		t.Error("allocations", n)
	}
}
