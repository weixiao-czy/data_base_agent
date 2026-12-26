// Package prompts embeds the same templates used by the Python CLI and GUI.
package prompts

import _ "embed"

//go:embed restate.md
var Restate string

//go:embed probe.md
var Probe string

//go:embed plan_card.md
var PlanCard string
