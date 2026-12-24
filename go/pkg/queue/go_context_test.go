//ff:type feature=queue type=model
//ff:what goContext — test tangine Context that is also a context.Context (host request context)
package queue

import (
	"context"

	"github.com/tangine/tangine/go/pkg/tangine"
)

// goContext is a tangine Context that also implements context.Context, the
// way a host hands its request context to do functions (tangine.GoContext).
type goContext struct {
	context.Context
	*tangine.MapContext
}
