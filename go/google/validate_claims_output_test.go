//ff:func feature=google type=util control=sequence
//ff:what TestValidateClaimsOutput — 통과한 신원을 google 출력에 쓴다
package google

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestValidateClaimsOutput calls ValidateClaims directly on an accepted
// tokeninfo and reads the google output it writes.
func TestValidateClaimsOutput(t *testing.T) {
	t.Setenv("TANGSTD_GOOGLE_TEST_CLIENT_ID", testClientID)
	ctx := tangine.NewContext()
	err := ValidateClaims(ctx, tangine.Backing{
		tangine.InSpec{Name: "tokeninfo", Value: validInfo()},
		tangine.InSpec{Name: "client-id-env", Value: "TANGSTD_GOOGLE_TEST_CLIENT_ID"},
		tangine.OutSpec{Name: "google", Path: []string{"g"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	g, _ := ctx.Get("g")
	m, ok := g.(map[string]any)
	if !ok || m["sub"] != "1234567890" || m["email"] != "person@gmail.com" {
		t.Errorf("google = %#v", g)
	}
}
