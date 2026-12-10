package ui

import (
	"reflect"
	"testing"

	"soln-teachermodule/types"
)

func TestGroupFlags(t *testing.T) {
	got := GroupFlags([]types.Flag{
		{Kind: types.FlagLowAccuracy, MinigameID: 3},
		{Kind: types.FlagGotStuck, MinigameID: 3},
		{Kind: types.FlagLowAccuracy, MinigameID: 7},
	})
	want := []FlagGroup{{types.FlagLowAccuracy, 2}, {types.FlagGotStuck, 1}}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("GroupFlags = %v, want %v", got, want)
	}
	if GroupFlags(nil) != nil {
		t.Error("GroupFlags(nil) should be nil")
	}
}
