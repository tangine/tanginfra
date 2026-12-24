//ff:func feature=mail type=util control=iteration dimension=1
//ff:what TestSendTemplateEmail — renders with data and sends via SMTP_* env; bad inputs, template errors and SMTP failure are errors
package mail

import (
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/tangine/tangine/go/pkg/tangine"
)

func TestSendTemplateEmail(t *testing.T) {
	host, port, got := serveFakeSMTP(t)
	t.Setenv("SMTP_HOST", host)
	t.Setenv("SMTP_PORT", strconv.FormatInt(port, 10))
	t.Setenv("SMTP_FROM", "a@x.test")
	ctx := tangine.NewContext()
	in := func(name string, v any) tangine.InSpec { return tangine.InSpec{Name: name, Value: v} }
	all := tangine.Backing{in("to", "b@x.test"), in("subject", "Hi"), in("template-name", "<h1>Hello</h1>")}
	withData := tangine.Backing{all[0], all[1], in("template-name", "<h1>Hello {{.name}}</h1>"), in("data", map[string]any{"name": "Kim"})}
	if err := SendTemplateEmail(ctx, withData); err != nil {
		t.Fatal(err)
	}
	if msg := <-got; !strings.Contains(msg, "text/html") || !strings.Contains(msg, "<h1>Hello Kim</h1>") {
		t.Fatalf("message %q", msg)
	}
	for i := range all {
		if err := SendTemplateEmail(ctx, append(append(tangine.Backing{}, all[:i]...), all[i+1:]...)); err == nil {
			t.Fatalf("expected error without %s", all[i].(tangine.InSpec).Name)
		}
	}
	for _, src := range []string{"{{", `{{template "missing"}}`} {
		if err := SendTemplateEmail(ctx, tangine.Backing{all[0], all[1], in("template-name", src)}); err == nil {
			t.Fatalf("expected template error for %q", src)
		}
	}
	ln, _ := net.Listen("tcp", "127.0.0.1:0")
	t.Setenv("SMTP_PORT", strconv.Itoa(ln.Addr().(*net.TCPAddr).Port))
	ln.Close()
	if err := SendTemplateEmail(ctx, all); err == nil {
		t.Fatal("expected SMTP error")
	}
}
