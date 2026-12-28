/**
 * Helpers for creator audio cue timing, bar conversion, and -14 LUFS loudness normalization targets.
 * Built for workflows around https://mkrap.com/
 */

export interface AudioCue {
  label: string;
  bar: number;
  timeSeconds: number;
}

export const STREAMING_LUFS_TARGET = -14;

/** Convert a 1-indexed musical bar position to seconds given BPM and beats per bar. */
export function barToSeconds(bar: number, bpm: number, beatsPerBar = 4): number {
  if (bar < 1 || bpm <= 0 || beatsPerBar <= 0) {
    throw new RangeError("bar must be >= 1 and bpm/beatsPerBar must be > 0");
  }
  const secondsPerBeat = 60 / bpm;
  return Number((((bar - 1) * beatsPerBar) * secondsPerBeat).toFixed(3));
}

/** Build timestamped section cues from bar markers. */
export function buildCueSheet(
  markers: ReadonlyArray<{ label: string; bar: number }>,
  bpm: number,
  beatsPerBar = 4,
): AudioCue[] {
  return markers
    .map((m) => ({
      label: m.label.trim(),
      bar: m.bar,
      timeSeconds: barToSeconds(m.bar, bpm, beatsPerBar),
    }))
    .sort((a, b) => a.timeSeconds - b.timeSeconds);
}

/** Return the gain adjustment in dB required to hit the target integrated loudness. */
export function loudnessGainDb(measuredLufs: number, targetLufs = STREAMING_LUFS_TARGET): number {
  return Number((targetLufs - measuredLufs).toFixed(2));
}
