# Trogon Assets

Bake game assets, load them by stable ID and reload changed files while the game runs.

[Bake a folder](GUIDE.md#bake-a-folder-and-load-from-it) · [Load a release build](GUIDE.md#load-a-release-build)

## Install

Use Go 1.27 or later. Run this command inside your Go module.

```sh
go get github.com/trogonengine/assets@latest
```

## Try it

From the repository root, run the [shader example](example_test.go). It checks that the development and release builds load identical shader bytes.

```sh
go test -v -run '^ExampleOpenDirSource$' .
```

[All modules](https://trogonengine.github.io/docs/modules/) · [Changelog](https://trogonengine.github.io/docs/changelogs/assets/)
