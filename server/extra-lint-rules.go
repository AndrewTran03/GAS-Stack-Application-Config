//go:build ruleguard

package gorules

import (
	"github.com/quasilyte/go-ruleguard/dsl"
)

// Ruleguard requires literal, compile-time constant string arguments for
// both Where().Matches() and Report() - it type-checks the rule file and
// calls go/constant.StringVal() on these arguments, which panics on
// anything that isn't a genuine Go constant (e.g. a fmt.Sprintf/strings.Join
// call result). So the prefix list below must be kept in sync by hand.
func boolNaming(m dsl.Matcher) {
	// Package-Level
	m.Match(
		`var $v, $*_ bool`, `var $_, $v, $*_ bool`, `var $_, $_, $v, $*_ bool`,
		`var $v, $*_ = $*_`, `var $_, $v, $*_ = $*_`, `var $_, $_, $v, $*_ = $*_`,
		`const $v, $*_ bool = $*_`, `const $_, $v, $*_ bool = $*_`, `const $_, $_, $v, $*_ bool = $*_`,
		`const $v, $*_ = $*_`, `const $_, $v, $*_ = $*_`, `const $_, $_, $v, $*_ = $*_`,
	).
		Where(m["v"].Type.AssignableTo("bool") &&
			m["v"].Object.IsGlobal() &&
			m["v"].Text != "_" &&
			!m["v"].Text.Matches(`^(ok|found)$|^[a-zA-Z][a-zA-Z0-9]*(Ok|Found)$`) &&
			!m["v"].Text.Matches(`^([Ii]s|[Ss]hould|[Hh]as|[Cc]an|[Cc]ould|[Nn]eeds|[Mm]ay|[Mm]ust|[Dd]oes|[Ww]ill)[A-Z]`)).
		At(m["v"]).
		Report(`Package-level boolean '$v' should start with one of the following verb prefixes: is/Is, should/Should, has/Has, can/Can, could/Could, needs/Needs, may/May, must/Must, does/Does, will/Will`)

	// Function-Local
	m.Match(
		`$v, $*_ := $*_`, `$_, $v, $*_ := $*_`, `$_, $_, $v, $*_ := $*_`,
		`var $v, $*_ bool`, `var $_, $v, $*_ bool`, `var $_, $_, $v, $*_ bool`,
		`var $v, $*_ = $*_`, `var $_, $v, $*_ = $*_`, `var $_, $_, $v, $*_ = $*_`,
		`const $v, $*_ bool = $*_`, `const $_, $v, $*_ bool = $*_`, `const $_, $_, $v, $*_ bool = $*_`,
		`const $v, $*_ = $*_`, `const $_, $v, $*_ = $*_`, `const $_, $_, $v, $*_ = $*_`,
	).
		Where(m["v"].Type.AssignableTo("bool") &&
			!m["v"].Object.IsGlobal() &&
			m["v"].Text != "_" &&
			!m["v"].Text.Matches(`^(ok|found)$|^[a-z][a-zA-Z0-9]*(Ok|Found)$`) &&
			!m["v"].Text.Matches(`^(is|should|has|can|could|needs|may|must|does|will)[A-Z]`)).
		At(m["v"]).
		Report(`Boolean variable '$v' should start with one of the following verb prefixes: is, should, has, can, could, needs, may, must, does, will`)
}
