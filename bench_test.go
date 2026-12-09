package veto_test

import (
	"testing"

	"github.com/luminyra/veto"
)

var (
	benchName   = veto.MaxRunes(64)
	benchRole   = veto.OneOf("admin", "member", "viewer")
	benchMethod = veto.OneOf("password", "federated")
	benchPage   = veto.Between[int32](0, 100)
)

type signUp struct {
	name, email string
	roles       []string
	method      string
	pageSize    int32
}

func (r signUp) Validate() error {
	return veto.All(
		veto.Field("name", r.name, veto.Required, benchName),
		veto.Field("email", r.email, veto.Required, veto.Email),
		veto.Each("roles", r.roles, benchRole),
		veto.Field("method", r.method, benchMethod),
		veto.Field("page_size", r.pageSize, benchPage),
	)
}

func TestValidRequestAllocations(t *testing.T) {
	req := signUp{"Ada", "ada@example.com", []string{"admin", "viewer"}, "password", 20}
	if got := testing.AllocsPerRun(1000, func() {
		if err := req.Validate(); err != nil {
			t.Fatal(err)
		}
	}); got != 0 {
		t.Fatalf("valid request allocated %.2f times per call", got)
	}
}

func BenchmarkValidateRequest(b *testing.B) {
	for _, tc := range []struct {
		name      string
		req       signUp
		wantError bool
	}{
		{"valid", signUp{"Ada", "ada@example.com", []string{"admin", "viewer"}, "password", 20}, false},
		{"invalid", signUp{"", "ada@", []string{"admin", "owner"}, "password", 101}, true},
	} {
		b.Run(tc.name, func(b *testing.B) {
			b.ReportAllocs()
			for b.Loop() {
				if err := tc.req.Validate(); (err != nil) != tc.wantError {
					b.Fatal(err)
				}
			}
		})
	}
}
