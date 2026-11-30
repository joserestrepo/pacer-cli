package domain

import "testing"

// Spec: fatigue-checkin. "pacer checkin N" without flags is the end
// check-in, so the zero value of Moment must be MomentEnd.
func TestMomentZeroValueIsEnd(t *testing.T) {
	var m Moment
	if m != MomentEnd {
		t.Errorf("zero Moment = %v, want MomentEnd", m)
	}
	if MomentStart == MomentEnd {
		t.Error("MomentStart equals MomentEnd")
	}
}

// The anchors are the scale itself: 1 fresh ... 5 drained, one per value.
func TestAnchorsMatchTheScale(t *testing.T) {
	anchors := []Anchor{AnchorFresh, AnchorGood, AnchorOkay, AnchorTired, AnchorDrained}

	if MinValue != 1 || MaxValue != 5 {
		t.Fatalf("scale = %d..%d, want 1..5", MinValue, MaxValue)
	}
	if len(anchors) != MaxValue-MinValue+1 {
		t.Fatalf("%d anchors, want one per value of the scale", len(anchors))
	}
	for i, a := range anchors {
		if want := Anchor(MinValue + i); a != want {
			t.Errorf("anchor %d = %d, want %d", i, a, want)
		}
	}
}

// Lang values are persisted codes, so they must never change.
func TestLangCodes(t *testing.T) {
	if LangEN != "en" || LangES != "es" {
		t.Errorf("LangEN, LangES = %q, %q, want \"en\", \"es\"", LangEN, LangES)
	}
}
