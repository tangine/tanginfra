//ff:func feature=google type=util control=iteration dimension=1
//ff:what firstRebuttal — 판정 trace 에서 선언 순서로 처음 성립한 반박 규칙의 근거 오류를 고른다
package google

import (
	"errors"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// firstRebuttal returns the evidence error of the first activated counter in
// trace (trace entries follow declaration order), or a generic rejection
// when none carries an error.
func firstRebuttal(trace []tangine.TraceEntry) error {
	for _, e := range trace {
		if err, ok := e.Evidence.(error); ok && e.Role == "counter" && e.Activated {
			return err
		}
	}
	return errors.New("google: claims rejected")
}
