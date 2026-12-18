# Trogon Animation

Play, blend and retarget skeletal animations, drive facial expressions and solve inverse kinematics on a fixed tick clock.

[Go packages](https://trogonengine.github.io/docs/guides/modules/#animation) · [All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/animation/)

## Blend idle and walk clips

Run this [example](character_test.go) from the repository root with Go 1.27 or later.

```sh
go test -v -run '^ExampleGraph$' .
```

The graph switches from idle to walking when speed rises above 0.1. It emits footsteps at ticks 2 and 6 and moves the character four units.

[Install](GUIDE.md#install) · [Play a loop](GUIDE.md#play-a-loop) · [Retargeting](GUIDE.md#retargeting)
