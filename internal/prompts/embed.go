// Package prompts embeds the research assistant instructions.
package prompts

import _ "embed"

//go:embed restate.md
var Restate string

//go:embed probe.md
var Probe string

//go:embed plan_card.md
var PlanCard string
