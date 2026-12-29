# @tengbot/mkrap-audio-cue

Zero-dependency TypeScript and Go utilities for converting musical bar markers to exact timestamps and calculating `-14 LUFS` normalization gain for creator audio/video delivery pipelines. Built alongside [MKRap — AI Rap Generator](https://mkrap.com/).

## TypeScript / JSR Usage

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

## Go Usage

```bash
go get github.com/tengbot/mkrap-audio-cue@v0.1.0
```

```go
package main

import (
    "fmt"
    mkrapcue "github.com/tengbot/mkrap-audio-cue"
)

func main() {
    cues, _ := mkrapcue.BuildCueSheet(96, 4, 16, 0.0)
    fmt.Printf("First cue: %+v\n", cues[0])
    fmt.Printf("Gain to -14 LUFS: %.2f dB\n", mkrapcue.GainDBForLUFS(-18.5, mkrapcue.DefaultTargetLUFS))
}
```

## Links

- [AI Rap Generator](https://mkrap.com/) — browser-based custom rap song & music video studio (no login or card to try).
- [Custom Roast Rap Maker](https://mkrap.com/) — turn friend roasts and birthday messages into shareable tracks.

## License

MIT
