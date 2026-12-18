# Trogon Animation

Play and blend skeletal animations. A [clock](clock.go) advances clips and fires markers on simulation ticks. You can [sample the pose](pose.go) separately for rendering. The package name is `anim`.

## Play a loop

This two-tick loop has a marker on each footfall. Four half-speed advances visit tick zero on entry, tick one and the start of the next loop.

```go
package main

import (
	"fmt"

	"github.com/trogonengine/animation"
)

func main() {
	clips := []anim.Clip{{
		Name: "walk", Duration: 2, Loop: true,
		Events: []anim.Marker{{Tick: 0, ID: 1}, {Tick: 1, ID: 2}},
	}}
	if err := clips[0].Validate(); err != nil {
		panic(err)
	}
	var clock anim.Clock
	emit := func(id uint16) { fmt.Println(id) }
	for range 4 {
		clock.Advance(clips, 0, uint32(anim.One/2), emit)
	}
	// Prints 1, 2, 1 on separate lines.
}
```

- `Advance` takes a clip index and a rate in 16.16 fixed point. Use `uint32(anim.One)` for one clip tick per call. Copy the clock to save playback state.
- Markers need nonzero IDs and nondecreasing ticks. Place loop seam markers at tick zero. A single call can cross several loops and emit each marker several times. Pass `nil` to discard events.
- Switching clips starts the target at zero and advances it in the same call. Only the target emits markers. `Fade` counts calls to `Advance`, even at zero rate. Skip the call to pause both time and blending.

## Sample a rig

1. Use [`FromModel`](model.go) with a skin binding index, or build a `Rig` by hand and call `Validate`. Place parents before children and give roots a parent of `-1`. Each clip needs one track per joint. Empty channels use the joint's bind transform.
2. Allocate `model` and, for skinning, a separate `skin` slice of `mgl32.Mat4`, each with one entry per joint. `rig.Pose(clock, model, skin)` writes model-space transforms and the corresponding transforms multiplied by the inverse bind matrices. Pass `nil` for `skin` to skip skinning.
3. Use `GatherPalette` to reorder the skin matrices into a destination with one entry per binding joint. For a single attachment, `rig.Socket(clock, joint)` evaluates just the ancestor chain.

## Test

Run the [clock](clock_test.go) and [pose](pose_test.go) tests from this repository with Go 1.27.1.

```sh
GOWORK=off CGO_ENABLED=0 go test ./...
```

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
