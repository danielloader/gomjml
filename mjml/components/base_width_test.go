package components

import (
	"testing"

	"github.com/preslavrachev/gomjml/parser"
)

// A container width that was set, 0 included, is the effective width in both
// its int and string forms; an unset one is the default body width.
func TestEffectiveWidthString(t *testing.T) {
	bc := NewBaseComponent(&parser.MJMLNode{}, nil)
	if got, want := bc.GetEffectiveWidthString(), GetDefaultBodyWidth(); got != want {
		t.Errorf("unset: GetEffectiveWidthString() = %q, want %q", got, want)
	}
	for width, want := range map[int]string{0: "0px", -20: "-20px", 720: "720px"} {
		bc.SetContainerWidth(width)
		if got := bc.GetEffectiveWidthString(); got != want {
			t.Errorf("SetContainerWidth(%d): GetEffectiveWidthString() = %q, want %q", width, got, want)
		}
	}
}
