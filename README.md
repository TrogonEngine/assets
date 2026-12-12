# Trogon Assets

Asset loading, import, baking and hot reload for Trogon.

The root package manages asset sources, caching and change notifications. The [bake package](bake) imports source assets. The CLI that composes these importers lives in [Trogon](https://github.com/TrogonEngine/trogon/tree/main/cmd/assetbake).

## Development

Use Go 1.27.1. To test the pinned dependencies in a standalone checkout, run

```sh
GOWORK=off CGO_ENABLED=0 go test -short ./...
```

Extracted from [Trogon](https://github.com/TrogonEngine/trogon/commit/397f5c803608bfee4ca7b4846186c48aba93b707). See the [SDK](https://github.com/TrogonEngine/trogon) for the module map and integration checks. No project-wide licence has been selected.
