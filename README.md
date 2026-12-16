# Trogon Assets

Import source files, bake them and load them by a stable ID. In development, a saved file reloads in the running game.

[Documentation](https://trogonengine.github.io/docs/assets/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/assets@latest
```

Needs Go 1.27 or later.

## Bake a folder and load from it

Place a PNG at `assets/crate.png` and run this program from the directory containing the `assets` folder. It bakes the folder, starts the registry and prints the texture's GUID.

```go
package main

import (
	"context"
	"fmt"

	"github.com/trogonengine/assets"
	"github.com/trogonengine/assets/bake"
	"github.com/trogonengine/core"
)

func main() {
	baker, err := bake.Open(bake.Config{Root: "assets"})
	if err != nil {
		panic(err)
	}
	defer baker.Close()
	if problems := baker.Problems(); len(problems) != 0 {
		panic(problems[0])
	}
	if err := baker.BakeAll(context.Background()); err != nil {
		panic(err)
	}
	id, ok := baker.GUIDOf("crate.png")
	if !ok {
		panic("crate.png missing from scan")
	}

	plugin := assets.NewPlugin(assets.Config{Source: baker, Watch: true})
	app := core.NewApp(plugin)
	if err := app.Start(); err != nil {
		panic(err)
	}
	defer app.Shutdown()
	fmt.Println(id)
}
```

[`bake.Open`](bake/baker.go) scans the folder and creates missing `.meta` files beside recognised sources. Commit each sidecar and move it with its source to preserve the GUID. When copying a source, give the copy its own ID. Pass `GUIDOf` a path relative to the asset root with the exact case and forward slashes.

Check `Baker.Problems()` even when opening succeeds. It reports problems such as duplicate GUIDs, orphaned sidecars and conflicting names. For a read-only check, use [`bake.Check`](bake/paths.go).

## Load during play

1. After startup, call `plugin.Registry()` and create a scope with `NewScope`. Call `Request` with the scope, GUID and asset kind. It returns a handle immediately.
2. Keep driving frames. The [apply system](plugin.go) installs finished loads during `PreUpdate`. Check `Status` for readiness or failure. Waiting in a loop on the frame thread prevents that work from running.
3. Keep the handle across [hot reloads](hotreload_test.go). A failed reload preserves the last good data. Call `ReleaseScope` when leaving a level. [Other scopes](registry_test.go) can keep shared assets alive.

## Load a release build

Choose a [source](source.go) for `assets.Config.Source`, leave watching off and keep the source open until the app shuts down. Pass `DefaultLimits()` from `github.com/trogonengine/core/contracts/assets` for standard size limits. The runtime can read these formats without linking the importers.

| Baked output | How to load it |
| --- | --- |
| Directory of `<guid>.g3b` files from `Baker.Export` | `assets.OpenDirSource`. Give each export a dedicated directory because later exports remove obsolete baked files. |
| A `.pak` beside the binary | `assets.OpenPakFile`. The [pak test](pakbake_test.go) converts `Baker.Objects` to entries for `pak.Write`. |
| An embedded `.pak` | `assets.OpenPakBytes` |

Run the [shader example](example_test.go) from this repository. It creates a temporary WGSL file, exports it and checks that the baker and directory source return identical bytes for its GUID.

```sh
GOWORK=off CGO_ENABLED=0 go test -run '^ExampleOpenDirSource$' -v .
```

## What it imports

| Source | Result |
| --- | --- |
| `.png`, `.jpg`, `.jpeg` | Textures with mips and block compression where supported |
| `.psd`, `.psb`, `.kra`, `.ora`, `.aseprite`, `.ase` | The same, from the picture with all visible layers. Neither Photoshop, Krita nor Aseprite is needed. Aseprite animation frames lie side by side |
| `.glb`, `.gltf` | Models, meshes, materials, skins, animations and morph targets |
| `.material` | Materials, from JSON |
| `.wgsl` | Shaders, with `#include` |
| `.wav`, `.ogg` | Resident PCM clips or streaming Ogg Vorbis, with optional loop points in source frames and an exclusive end |
| `.hdr` | A prefiltered sky from a Radiance environment map |

To write a release `.pak`, prefilter a sky or check loudness from the command line, use the SDK's [assetbake](https://github.com/TrogonEngine/trogon/tree/main/cmd/assetbake).

## Work in Blender and other programs

`assetlink` converts the files of other programs into sources from the table
above, then watches the folder and converts again on every save:

```sh
go run github.com/trogonengine/assets/cmd/assetlink assets
```

| Source | Program | Result |
| --- | --- | --- |
| `.blend`, `.fbx`, `.obj`, `.stl`, `.ply`, `.abc`, `.usd`, `.usda`, `.usdc`, `.usdz` | [Blender](https://www.blender.org/) | `crate.blend.glb` beside `crate.blend` |
| `.svg` | [Inkscape](https://inkscape.org/) | `.png` |
| `.mp3`, `.flac`, `.m4a`, `.opus`, `.aif`, `.aiff` | [FFmpeg](https://ffmpeg.org/) | `.wav` |

You need only the programs of the files you have; it is checked with Blender
5.3, Inkscape 1.4 and FFmpeg. Commit the results: a game
or a build server then needs none of the programs. `-once` converts and stops,
and `-to` puts the results in another folder.

In Blender you can skip even the save. `assetlink -install-blender` adds a
**Trogon** tab to the sidebar of the 3D view (press N). **Send** exports the
scene, **Export on save** does so with every save, and **Live** does so a
moment after every change in Object Mode. A game that watches the folder shows
the change while it runs.

The add-on and `assetlink` give each mesh, material and image a lasting ID
(`trogon_id` in its glTF extras), so scenes keep pointing at the right one when
you rename, reorder or add things in Blender.

Other programs take a few lines of JSON, passed with `-tools`. The file names
programs to run, so use only one you trust:

```json
{"tools": [{
  "name": "houdini", "from": [".hip"], "to": ".glb",
  "command": ["hython", "export.py", "{in}", "{out}"]
}]}
```

From Go, package [`link`](link/link.go) does the same.

## Morph targets

The glTF importer keeps morph targets (blend shapes) with their names
(`extras.targetNames`), default weights and weight animations. Targets may
change positions, normals and tangents, and use sparse accessors. A mesh stores
only the vertices that move, as 16-bit steps of the largest delta: each
component is within 1/65534 of that delta. LODs and meshlets stay as they are
for the base shape. [Format](https://github.com/TrogonEngine/core/blob/main/contracts/assets/morph.go).

By default, a mesh with a single submesh and at least 2,048 triangles gets meshlets and a level-of-detail chain. Set `"no_lod": true` in the source's `.meta` settings to disable both. See the [LOD test](bake/gltf_lod_test.go) and the [morph tests](bake/morph_test.go).

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Omit `-short` to include the [conversion tests](link/programs_test.go). They run Blender, Inkscape and FFmpeg when those programs are installed.

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
