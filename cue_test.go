package mkrapcue

import (
	"math"
	"testing"
)

func TestBarDurationSeconds(t *testing.T) {
	dur, err := BarDurationSeconds(120, 4)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if math.Abs(dur-2.0) > 1e-9 {
		t.Fatalf("expected 2.0s at 120 BPM 4/4, got %v", dur)
	}
}

func TestBuildCueSheet(t *testing.T) {
	cues, err := BuildCueSheet(96, 4, 4, 0.5)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cues) != 4 {
		t.Fatalf("expected 4 cues, got %d", len(cues))
	}
	if cues[0].Seconds != 0.5 || cues[1].Seconds != 3.0 {
		t.Fatalf("unexpected cue times: %+v", cues)
	}
}

func TestGainDBForLUFS(t *testing.T) {
	g := GainDBForLUFS(-18.5, DefaultTargetLUFS)
	if g != 4.5 {
		t.Fatalf("expected 4.5 dB, got %v", g)
	}
}
