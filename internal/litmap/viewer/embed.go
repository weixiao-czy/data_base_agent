// Package viewer embeds the self-contained literature map.
package viewer

import _ "embed"

//go:embed template.html
var HTML string
