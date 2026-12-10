package ui

import "soln-teachermodule/types"

// FlagGroup is one chip in a student's flag list: a kind and how many scenes raised it.
type FlagGroup struct {
	Kind  types.FlagKind
	Count int
}

// GroupFlags folds a student's flags into one chip per kind, in first-seen order. A
// student with low accuracy on two scenes used to get two identical "Low accuracy"
// chips side by side; now it's one, with a count.
func GroupFlags(flags []types.Flag) []FlagGroup {
	var groups []FlagGroup
	index := map[types.FlagKind]int{}
	for _, f := range flags {
		if i, ok := index[f.Kind]; ok {
			groups[i].Count++
			continue
		}
		index[f.Kind] = len(groups)
		groups = append(groups, FlagGroup{Kind: f.Kind, Count: 1})
	}
	return groups
}
