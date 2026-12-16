# Trogon Assets

Import source files, bake them and load them by a stable ID. In development, a saved file reloads in the running game.

[Guide](https://trogonengine.github.io/guide/#assets) · [All modules](https://trogonengine.github.io/#modules) · [Changelog](CHANGELOG.md)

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
| `.glb`, `.gltf` | Models, meshes, materials, skins, animations and morph targets |
| `.material` | Materials, from JSON |
| `.wgsl` | Shaders, with `#include` |
| `.wav` | Sound clips with optional loop points |

To write a release `.pak`, prefilter a sky or check loudness from the command line, use the SDK's [assetbake](https://github.com/TrogonEngine/trogon/tree/main/cmd/assetbake).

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
