// Package mkrapcue provides zero-dependency helpers for rap verse bar-to-seconds
// cue timing, BPM beat alignment, and -14 LUFS loudness normalization math.
//
// Companion audio timing utility for MKRap (https://mkrap.com/).
package mkrapcue

import (
	"fmt"
	"math"
)

// DefaultTargetLUFS is the standard streaming loudness target.
const DefaultTargetLUFS = -14.0

// CuePoint marks a bar boundary and its timestamp in seconds.
type CuePoint struct {
	Bar     int     `json:"bar"`
	Seconds float64 `json:"seconds"`
	Label   string  `json:"label,omitempty"`
}

// BarDurationSeconds returns the length of one bar given BPM and beats per bar.
func BarDurationSeconds(bpm float64, beatsPerBar int) (float64, error) {
	if bpm <= 0 {
		return 0, fmt.Errorf("bpm must be positive, got %v", bpm)
	}
	if beatsPerBar <= 0 {
		return 0, fmt.Errorf("beatsPerBar must be positive, got %d", beatsPerBar)
	}
	return (60.0 / bpm) * float64(beatsPerBar), nil
}

// BuildCueSheet generates evenly spaced bar cue timestamps starting at offsetSeconds.
func BuildCueSheet(bpm float64, beatsPerBar, totalBars int, offsetSeconds float64) ([]CuePoint, error) {
	if totalBars <= 0 {
		return nil, fmt.Errorf("totalBars must be positive, got %d", totalBars)
	}
	barDur, err := BarDurationSeconds(bpm, beatsPerBar)
	if err != nil {
		return nil, err
	}
	cues := make([]CuePoint, totalBars)
	for i := 0; i < totalBars; i++ {
		sec := offsetSeconds + float64(i)*barDur
		cues[i] = CuePoint{
			Bar:     i + 1,
			Seconds: math.Round(sec*1000) / 1000,
			Label:   fmt.Sprintf("Bar %d", i+1),
		}
	}
	return cues, nil
}

// GainDBForLUFS computes the gain adjustment in dB to reach targetLUFS from measuredLUFS.
func GainDBForLUFS(measuredLUFS, targetLUFS float64) float64 {
	return math.Round((targetLUFS-measuredLUFS)*100) / 100
}

// LinearGainFromDB converts a decibel gain delta into a linear amplitude multiplier.
func LinearGainFromDB(gainDB float64) float64 {
	return math.Pow(10, gainDB/20.0)
}
