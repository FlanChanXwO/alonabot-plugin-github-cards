# Package and release GitHub Cards

English · [简体中文](releasing.md)

## Verify a local package

Prepare a matching CLI and run the relevant [development checks](development.en-US.md). Build one local archive first:

```fish
alonabot pack . --target linux/amd64 --out bin
```

The archive should contain the plugin declaration, executable, resources, and `LICENSE`.

## Prepare a version

1. Check the version and `source` in `plugin.yaml`.
2. Update `changelog/<version>/en-US.md` and `zh-CN.md`. Use a version heading and categories; summarize what shipped and what users need to do. See the [Core changelog guide](https://github.com/AlonaBot/AlonaBot/blob/main/changelog/README.md).
3. Merge using the [contribution workflow](../../CONTRIBUTING.md). Confirm that GitHub Actions can write release content.
4. After authorization to release, create and push the matching version tag at the release commit.

```fish
set -l version 0.2.0
git tag "v$version"
git push origin "v$version"
```

## What the workflow checks

The [release workflow](../../.github/workflows/release.yml) runs on `v*` tags. It builds the CLI from the pinned SDK, runs tests, vet, and declaration validation, then calls [release.sh](../../scripts/release.sh).

The script validates the version, source, and bilingual changelog. It rebuilds `dist/`, packages Linux amd64/arm64, macOS amd64/arm64, and Windows amd64, and checks for `LICENSE` in each archive. The workflow publishes the archives and bilingual `dist/notes.md` to GitHub Releases.

Investigate the first error before retrying with the SDK pinned at the tag. Coordinate cross-component changes with Core maintainers.

<a id="upgrade-013"></a>

## Existing installations

See [Upgrade from v0.1.3 or roll back](../usage.md#upgrade-013) for backups and legacy conversation handling.
