# Trogon Animation

Play and blend skeletal animations. Import `github.com/trogonengine/animation` as `anim`. [Pose evaluation](pose.go) uses joint-local transforms.

## Retargeting

[`retarget`](retarget) plays the clips of one humanoid rig on another with different proportions, bind pose, joint axes or joint count. [Example](retarget/example_test.go).

```go
source, err := retarget.SkeletonOf(walker, 0)
target, err := retarget.SkeletonOf(hero, 0) // needs no clips
mapping, report, err := retarget.Auto(source, target)
err = report.Err() // names contested or missing bones
r, err := retarget.New(source, target, mapping, retarget.Options{})

rig, baked, err := r.Bake(walkerRig, nil) // offline: a target rig for Rig.Pose
r.Pose(walkerPose, model, skin)           // or per pose, without allocating
```

- `Auto` knows Mixamo, Unreal, Rigify, VRM and common glTF names. It skips a bone that two joints claim. Add or replace pairs by hand: a `Mapping` is a slice.
- Rotations transfer relative to the bind pose in model space. Limbs line up with the source's bind pose, so T-poses and A-poses mix. Hips motion scales with leg length. Bone lengths stay the target's. Source scale and other translation are dropped.
- Extra spine joints share the bend and extra limb joints share the twist. Other unpaired joints follow their parent.
- `BakeOptions.Distance` and `Angle` bound what key reduction may change in any joint's model-space position and rotation, at every whole tick and source key. `Baked` reports what it did change.
- `BakeOptions.Plant` and `PosePlanted` hold planted feet still with a two-bone solve and measure the slide that remains. Clips that walk in place need `Travel`, or `Step.Move` at runtime. Only the ankle is held, on level ground.
- Paired joints need positive bind scale, even on all axes wherever a paired joint hangs below.

`Channels` turns baked tracks into a model's animation channels.

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
