package strand

import (
	"slices"
	"testing"
)

func TestUnsetSettings(t *testing.T) {
	text := Makefile([]Include{{Name: "go", Text: "BIN ?= $(error name the program)\nOUT ?= bin\n"}})
	if got := UnsetSettings(text); !slices.Equal(got, []string{"BIN"}) {
		t.Errorf("UnsetSettings(%q) = %v", text, got)
	}
	if got := UnsetSettings("BIN := x\ninclude mk/go.mk\n"); got != nil {
		t.Errorf("a set one: %v", got)
	}
}
