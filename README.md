# Trogon Assets

Import files with [`assets/bake`](bake) and load them by stable ID with [`assets`](plugin.go). The same registry reads from a development cache, an exported directory or memory.

## Bake and load a shader

Run the [example](example_test.go) from the repository root with Go 1.27.1. It writes a small WGSL shader in a temporary directory, exports it and checks that both sources return identical bytes for its GUID.

```sh
GOWORK=off CGO_ENABLED=0 go test -run '^ExampleOpenDirSource$' -v .
```

1. [`bake.Open`](bake/baker.go) scans the source directory and writes a `.meta` file beside each recognized source that lacks one. Commit the sidecar and move it with the source to preserve the GUID. When duplicating a source, give the copy its own ID.
2. Check `Baker.Problems()` after opening. A successful scan can still report duplicate GUIDs, orphaned sidecars or conflicting names. For a read-only check, use [`bake.Check`](bake/paths.go).
3. Pass a path relative to the asset root to `GUIDOf`. Check its boolean result. Use the exact case of each path segment and forward slashes.
4. `Baker.Export` bakes all sources and writes `<guid>.g3b` files. Give each export a dedicated directory because a subsequent export removes obsolete baked files. Pass [`OpenDirSource`](source.go) the same directory and the asset contract's `DefaultLimits()`.

## Load during play

Register `assets.NewPlugin(assets.Config{Source: baker, Watch: true})` with the Core app for development. For exported files, pass the directory source and leave watching off. Keep the source open until the app shuts down.

- Get the registry from `plugin.Registry()` after startup. Create a scope with `NewScope`, then call `Request` with the scope, GUID and asset kind. It returns a handle immediately.
- Keep driving frames. The [apply system](plugin.go) installs finished loads in `PreUpdate`. Check `Status` for readiness or failure. A busy loop waiting for the handle would prevent the frame from advancing.
- Keep using the same handle across reloads. A failed reload preserves the last good data. Call `ReleaseScope` when leaving the level. Other scopes can keep shared assets alive.

See the [registry tests](registry_test.go), [hot reload tests](hotreload_test.go) and the SDK's [assetbake command](https://github.com/TrogonEngine/trogon/tree/main/cmd/assetbake).

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
