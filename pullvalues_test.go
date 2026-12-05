package metaget_test

import (
	"testing"

	"github.com/natanvictors/metaget"
)

func TestCommaSeparatedInt(t *testing.T) {
	_, games, _, err := metaget.GetValues("56.01", "1,644", ",")
	if err != nil {
		t.Error(err)
	}
	want := 1644

	if games != want {
		t.Errorf("expected %d, found %d", want, games)
	}
}
