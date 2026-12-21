//ff:type feature=config type=model
//ff:what Funcs — the config package has no TANGDOWN-callable functions (env helpers stay Go API)
package config

import "github.com/tangine/tangine/go/pkg/tangine"

// Funcs is empty: Get and MustGet read process environment variables for
// hand-written boot code. Infrastructure settings are not workflow inputs,
// so they are not exposed to TANGDOWN documents.
var Funcs = tangine.Registry{}
