# Trogon Assets

Import source files, bake them and load them by a stable ID. In development, a saved file reloads in the running game.

[Documentation](https://trogonengine.github.io/docs/assets/) · [All modules](https://trogonengine.github.io/docs/#modules) · [Changelog](CHANGELOG.md)

## Install

```sh
go get github.com/trogonengine/assets@latest
```

Needs Go 1.27 or later.

## Bake a folder and load from it

```go
package main

import (
	"context"
	"fmt"
	"log"

	"github.com/trogonengine/assets"
	"github.com/trogonengine/assets/bake"
	"github.com/trogonengine/core"
)

func main() {
	baker, err := bake.Open(bake.Config{Root: "assets"})
	if err != nil {
		log.Fatal(err)
	}
	defer baker.Close()
	if err := baker.BakeAll(context.Background()); err != nil {
		log.Fatal(err)
	}

	app := core.NewApp(assets.NewPlugin(assets.Config{Source: baker, Watch: true}))
	if err := app.Start(); err != nil {
		log.Fatal(err)
	}
	defer app.Shutdown()
	fmt.Println(baker.GUIDOf("crate.png"))
}
```

Baking writes a `.meta` file beside each source. It holds the asset's ID, so commit it and move it together with the source. A release build uses `assets.OpenPakFile` or `assets.OpenDirSource` instead and does not link the importers.

## What it imports

| Source | Result |
| --- | --- |
| `.png`, `.jpg` | Textures with mips, block-compressed |
| `.psd`, `.psb`, `.kra`, `.ora`, `.aseprite` | The same, from the picture with all visible layers. Neither Photoshop, Krita nor Aseprite is needed. Animation frames lie side by side |
| `.glb`, `.gltf` | Models, meshes, materials, skins, animations and morph targets |
| `.material` | Materials, from JSON |
| `.wgsl` | Shaders, with `#include` |
| `.wav` | Sound clips with optional loop points |

To write a release `.pak`, prefilter a sky or check loudness from the command line, use the SDK's [assetbake](https://github.com/TrogonEngine/trogon/tree/main/cmd/assetbake).

## Work in Blender and other programs

`assetlink` converts the files of other programs into sources from the table
above, then watches the folder and converts again on every save:

```sh
go run github.com/trogonengine/assets/cmd/assetlink assets
```

| Source | Program | Result |
| --- | --- | --- |
| `.blend`, `.fbx`, `.obj`, `.stl`, `.ply`, `.abc`, `.usd` | [Blender](https://www.blender.org/) | `crate.blend.glb` beside `crate.blend` |
| `.svg` | [Inkscape](https://inkscape.org/) | `.png` |
| `.mp3`, `.flac`, `.m4a`, `.opus`, `.aiff` | [FFmpeg](https://ffmpeg.org/) | `.wav` |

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

## Test

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

## Releases and license

Trogon is before 1.0, so a release can change an API or a file format in place. Each module has its own [version](VERSION) and tag. The [SDK](https://github.com/TrogonEngine/trogon) tests updates before it adopts them. See the [release policy](https://github.com/TrogonEngine/trogon/blob/main/docs/versions.md).

No license has been chosen for this module yet.
