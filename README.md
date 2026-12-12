# Trogon Animation

Skeletal poses, animation playback and blending for Trogon.

Import `github.com/trogonengine/animation` as `anim`. [Pose evaluation](pose.go) operates on local transforms and joints.

## Development

Use Go 1.27.1. To test the pinned dependencies in a standalone checkout, run

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Extracted from [Trogon](https://github.com/TrogonEngine/trogon/commit/397f5c803608bfee4ca7b4846186c48aba93b707). See the [SDK](https://github.com/TrogonEngine/trogon) for the module map and integration checks. No project-wide licence has been selected.
