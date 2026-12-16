# Trogon Animation

Play and blend skeletal animations. Import `github.com/trogonengine/animation` as `anim`. [Pose evaluation](pose.go) uses joint-local transforms.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Build a state machine

A [`GraphSpec`](graph.go) lists typed parameters, blend spaces, states and transitions. `Compile` checks it against a rig and reports every problem by name: unknown references, unreachable states, conditions that exclude each other, transitions that can never win. Characters share the compiled `Graph`.

```go
graph, err := anim.GraphSpec{
    Parameters: []anim.Parameter{{Name: "speed", Kind: anim.FloatParam}},
    Spaces: []anim.BlendSpace{{Name: "gait", X: "speed", Points: []anim.BlendPoint{{Clip: "walk", X: 1}, {Clip: "run", X: 3}}}},
    States: []anim.State{{Name: "idle", Clip: "idle"}, {Name: "move", Space: "gait"}},
    Transitions: []anim.Transition{
        {From: "idle", To: "move", Fade: 6, When: []anim.Condition{{Param: "speed", Op: anim.Above, Value: .1}}},
        {From: "move", To: "idle", Fade: 8, When: []anim.Condition{{Param: "speed", Op: anim.Below, Value: .1}}},
    },
    Entry: "idle",
    Root:  anim.Root{Joint: hips, Mode: anim.RootPlanar},
}.Compile(rig)
speed, err := graph.Float("speed")
state := graph.Start()

// Each tick:
state.SetFloat(speed, 2)
placement = placement.Then(graph.Advance(&state, uint32(anim.One), onMarker))
```

- [`GraphState`](state.go) is plain data. Copy it to take a snapshot, feed it to `Hash`, and run `Graph.Check` on loaded data. To interpolate for rendering, pose the last two states.
- Time is in 16.16 clip ticks. `Exit` counts ticks played since entry, across loops. `Fade` counts `Advance` calls whatever the rate. Graphs ignore `Clip.Fade`.
- Triggers stay set until a transition uses them. `Interrupt` picks which transitions may cut into a fade: those of the new state, those of the state it left, or none. Once the state it left is gone from the blend, those of the new state apply. Up to four states fade together, so cutting in does not pop. A fifth replaces the lightest.
- Clips in a [blend space](space.go) share one phase. Those with markers must list the same IDs in the same order. The heaviest clip fires them, at most once per cycle. While a clip without markers is heaviest, a marker is lost only if its moment passes in every clip. Fading-out states fire none.
- [Root motion](root.go) leaves the pose and comes back from `Advance`, blended like the pose. Y is up.

## Compose a character

A [`Character`](character.go) applies layers, then solvers, and writes matrices. `CharacterBatch` evaluates many through a `core.Pool` with the same result for any worker count.

```go
hero := anim.Character{
    Rig: rig,
    Layers: []anim.Layer{
        {Graph: graph, State: &state, Weight: 1},
        {Graph: wave, State: &waving, Weight: 1, Mask: rig.Branch(shoulder, 1)},
    },
    Solvers: []anim.Solver{&feet, &gaze},
    Pose: rig.NewPose(), Model: model, Skin: skin, Visible: true,
}
err := hero.Validate() // once, when the parts change
batch.Evaluate(pool, characters)
```

- A layer with a `Reference` pose adds its difference from it. Without one it replaces. [`Pose`](blend.go) has the same operations for your own buffers.
- [`TwoBone`](ik.go) reaches for a point and bends towards a pole direction. Set `Soft` to about `.05` so the limb eases into full reach.
- [`LookAt`](look.go) spreads a limited turn over a joint chain.
- [`FootPlacement`](foot.go) fits feet to ground heights and normals that you supply, such as ray cast hits. A foot with weight 0 ignores the ground and stays where the animation has it, even when another foot moves the pelvis. The solver keeps no history, so smooth steps in the ground yourself.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
