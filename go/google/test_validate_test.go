//ff:func feature=google type=util control=sequence
//ff:what validate — 시험 도우미: ValidateClaims 를 부르고 google 출력을 돌려준다
package google

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func validate(t *testing.T, info map[string]any) (map[string]any, error) {
	t.Helper()
	ctx := tangine.NewContext()
	err := ValidateClaims(ctx, tangine.Backing{
		tangine.InSpec{Name: "tokeninfo", Value: info},
		tangine.InSpec{Name: "client-id-env", Value: "TANGSTD_GOOGLE_TEST_CLIENT_ID"},
		tangine.OutSpec{Name: "google", Path: []string{"g"}},
	})
	g, _ := ctx.Get("g")
	m, _ := g.(map[string]any)
	return m, err
}
