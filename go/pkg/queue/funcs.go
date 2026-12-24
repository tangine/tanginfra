//ff:type feature=queue type=model
//ff:what Funcs — the queue package's TANGDOWN-callable functions (Publish)
package queue

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs lists the functions TANGDOWN documents may call from this package.
var Funcs = tangine.Registry{
	"Publish": {Fn: Publish, Usage: `
in:
  topic: string
  payload: any
  delay: int64
  priority: string
`},
}
