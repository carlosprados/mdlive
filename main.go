// Command mdlive turns Markdown into a branded, interactive HTML page.
package main

import (
	_ "embed"

	"github.com/carlosprados/mdlive/cmd"
)

// The agent skill travels inside the binary, so `mdlive skill install` works
// for someone who downloaded a release and has no checkout. It is embedded
// here because //go:embed cannot reach outside its package directory, and
// SKILL.md belongs at the repository root where people read it.
//
//go:embed SKILL.md
var skill string

func main() {
	cmd.SkillDoc = skill
	cmd.Execute()
}
