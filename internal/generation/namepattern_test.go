package generation

import (
	"reflect"
	"strings"
	"testing"
)

func TestFirstCombinationIsLeadingLetters(t *testing.T) {
	options, err := NameOptionsFor(`\1{3}\2{3}`, "jean", "dupont")
	if err != nil {
		t.Fatal(err)
	}
	if len(options) != 2 {
		t.Fatalf("want 2 segments, got %d", len(options))
	}
	if options[0][0] != "jea" || options[1][0] != "dup" {
		t.Errorf("leading combos = %q/%q, want jea/dup", options[0][0], options[1][0])
	}
}

func TestLastNameTokenAdvancesRightmostFirst(t *testing.T) {
	options, _ := NameOptionsFor(`\1{3}\2{3}`, "jean", "dupont")
	want := []string{"dup", "duo", "dun", "dut", "dpo"}
	if !reflect.DeepEqual(options[1][:5], want) {
		t.Errorf("got %v, want %v", options[1][:5], want)
	}
	if len(options[1]) != 20 { // C(6,3)
		t.Errorf("want 20 combos, got %d", len(options[1]))
	}
}

func TestAppliesNormalizationBeforeChoosingLetters(t *testing.T) {
	options, _ := NameOptionsFor(`\1{3}\2{3}`, "jean", "du jardin")
	if options[1][0] != "jar" {
		t.Errorf("got %q, want jar", options[1][0])
	}
}

func TestBareGroupTakesWholeComponent(t *testing.T) {
	options, _ := NameOptionsFor(`\1`, "jean", "dupont")
	want := [][]string{{"jean"}}
	if !reflect.DeepEqual(options, want) {
		t.Errorf("got %v, want %v", options, want)
	}
}

func TestCountLargerThanComponentIsClamped(t *testing.T) {
	options, _ := NameOptionsFor(`\1{10}`, "al", "x")
	want := [][]string{{"al"}}
	if !reflect.DeepEqual(options, want) {
		t.Errorf("got %v, want %v", options, want)
	}
}

func TestKeepsLiteralsBetweenGroups(t *testing.T) {
	options, _ := NameOptionsFor(`\1{1}-\2{1}`, "jean", "dupont")
	if options[0][0] != "j" || options[1][0] != "-" || options[2][0] != "d" {
		t.Errorf("got %q/%q/%q, want j/-/d", options[0][0], options[1][0], options[2][0])
	}
}

func TestRejectsUnsupportedGroup(t *testing.T) {
	if _, err := NameOptionsFor(`\3{2}`, "a", "b"); err == nil {
		t.Error("want error for \\3")
	}
}

func TestRejectsComponentWithNoUsableLetters(t *testing.T) {
	_, err := NameOptionsFor(`\1{3}\2{3}`, "de la", "dupont")
	if err == nil || !strings.Contains(err.Error(), "firstName") {
		t.Errorf("want error mentioning firstName, got %v", err)
	}
}
