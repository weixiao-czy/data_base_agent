// Package maptemplate embeds the same offline viewer used by render.py.
package maptemplate

import _ "embed"

//go:embed template.html
var HTML string
