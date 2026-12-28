# @tengbot/mkrap-audio-cue

Zero-dependency TypeScript utilities for converting musical bar markers to exact timestamps and calculating `-14 LUFS` normalization gain for creator audio/video delivery pipelines. Built alongside [MKRap](https://mkrap.com/).

## Usage

```ts
import { barToSeconds, buildCueSheet, loudnessGainDb } from "@tengbot/mkrap-audio-cue";

const cues = buildCueSheet([
  { label: "Intro", bar: 1 },
  { label: "Hook", bar: 9 },
  { label: "Verse", bar: 17 },
], 120);

console.log(cues);
// [{ label: "Intro", bar: 1, timeSeconds: 0 }, { label: "Hook", bar: 9, timeSeconds: 16 }, ...]

console.log(loudnessGainDb(-17.4)); // 3.4
```

## License

MIT
