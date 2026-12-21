//ff:func feature=google type=rule control=sequence
//ff:what TestGoogleVouches — 일반 규칙은 언제나 +1(근거 없음)
package google

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestGoogleVouches covers googleVouches' single branch.
func TestGoogleVouches(t *testing.T) {
	if got, ev := googleVouches(tangine.NewContext(), nil); got != 1 || ev != nil {
		t.Errorf("googleVouches = (%v, %v), want (1, nil)", got, ev)
	}
}
