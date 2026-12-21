//ff:func feature=mail type=util control=iteration dimension=1
//ff:what TestMailOptions — 선택 입력 label·default-from·default-base-url을 읽고(없으면 ""), 타입이 틀리면 오류
package mail

import (
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// TestMailOptions covers every branch of mailOptions: each optional input
// mistyped, all missing, and all given.
func TestMailOptions(t *testing.T) {
	in := func(name string, v any) tangine.InSpec { return tangine.InSpec{Name: name, Value: v} }
	cases := []struct {
		name              string
		backing           tangine.Backing
		label, from, base string
		wantErr           bool
	}{
		{"mistyped label", tangine.Backing{in("kind", 1)}, "", "", "", true},
		{"mistyped default-from", tangine.Backing{in("default-from", 1)}, "", "", "", true},
		{"mistyped default-base-url", tangine.Backing{in("default-base-url", 1)}, "", "", "", true},
		{"missing", nil, "", "", "", false},
		{"given", tangine.Backing{in("kind", "reset"), in("default-from", "a@x.test"), in("default-base-url", "https://x.test")},
			"reset", "a@x.test", "https://x.test", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			label, from, base, err := mailOptions(tangine.NewContext(), c.backing, "kind")
			if (err != nil) != c.wantErr || label != c.label || from != c.from || base != c.base {
				t.Errorf("mailOptions = (%q, %q, %q, %v), want (%q, %q, %q, wantErr %v)", label, from, base, err, c.label, c.from, c.base, c.wantErr)
			}
		})
	}
}
