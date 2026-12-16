# Trogon Assets

Load, cache and hot-reload assets. Import source files with [bake](bake) or run the SDK’s [assetbake CLI](https://github.com/TrogonEngine/trogon/tree/main/cmd/assetbake).

Go 1.27.1 · `GOWORK=off CGO_ENABLED=0 go test -short ./...`

[Trogon SDK](https://github.com/TrogonEngine/trogon) · No project-wide license selected.

## Morph targets

The glTF importer keeps morph targets (blend shapes) with their names
(`extras.targetNames`), default weights and weight animations. Targets may
change positions, normals and tangents, and use sparse accessors. A mesh stores
only the vertices that move, as 16-bit steps of the largest delta: each
component is within 1/65534 of that delta. LODs and meshlets stay as they are
for the base shape. [Format](https://github.com/TrogonEngine/core/blob/main/contracts/assets/morph.go).

## Releases

This module has its own [version](VERSION). A release tag must match that file. The [SDK](https://github.com/TrogonEngine/trogon) tests compatible updates before adopting them.

[Changelog](CHANGELOG.md) · [Release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md)
