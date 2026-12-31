# Contributing to the Seerr Requests Plugin

The [Prairie contribution guide](https://github.com/prairie-server/prairie-server/blob/main/CONTRIBUTING.md)
covers project-wide coordination, focused changes, evidence, AI disclosure, and
pull request expectations. Those requirements apply here; this guide adds the
plugin-specific workflow.

## Before you start

Open an [issue](https://github.com/prairie-server/prairie-plugin-requests-seerr/issues)
before changing routing, status mapping, configuration, or the advertised
capability. Bug fixes do not need one: describe the problem and how you verified
the fix in the pull request. This repository owns the Seerr adapter; plugin
contracts belong in
[`prairie-plugin-sdk`](https://github.com/prairie-server/prairie-plugin-sdk), while
request approval and reconciliation belong in
[`prairie-server`](https://github.com/prairie-server/prairie-server).

## Development setup

Use the Go version declared in `go.mod`. A local `go.work` may point at a sibling
SDK checkout while developing both repositories, but committed code and CI must
resolve the published SDK dependency with `GOWORK=off`. Never commit real
deployment URLs, API keys, or a local filesystem `replace` directive.

## Validate your change

```sh
GOWORK=off go test ./...
GOWORK=off go vet ./...
GOWORK=off go build ./...
GOWORK=off go run . manifest >/dev/null
gofmt -l .
GOWORK=off golangci-lint run ./...
GOWORK=off go test ./... -count=1 -covermode=atomic -coverprofile=coverage.out
./scripts/check-coverage.sh coverage.out
```

The manifest command must exit successfully and `gofmt -l .` should print
nothing. CI runs golangci-lint v2.14.0 on new issues only and enforces a 95%
statement coverage floor (`scripts/check-coverage.sh`). Add focused coverage for
server selection, requester mapping, duplicate recovery, status mapping, and upstream error handling
when those behaviors change.

## Open the pull request

Use a Conventional Commit title, explain any routing or retry risk, and paste the
actual validation results. Read the
[AI-assisted contribution policy](https://github.com/prairie-server/prairie-server/blob/main/docs/ai-contributions.md)
and include its disclosure block.

## Release

Maintainers cut releases. Pushing a `v<semver>` tag runs
[`release.yml`](.github/workflows/release.yml), which calls the shared
`Prairie-Server/.github` plugin release workflow. It builds the binaries, signs
them with GitHub artifact attestations, publishes the GitHub release, and asks
the [plugin catalog](https://github.com/prairie-server/prairie-plugins) to
pick it up. There is no manual-dispatch release.

The catalog is notified only for a full release, and only when the
`PRAIRIE_PLUGINS_DISPATCH_TOKEN` organization secret is available here. A prerelease tag (`vX.Y.Z-rc.1`)
publishes a GitHub prerelease and never notifies the catalog. If a full
release's notification failed, or was skipped because the secret was missing,
set the secret and re-run the release run's `Notify the prairie-plugins catalog`
job.

1. Open a pull request that sets `version` in `manifest.json` to the new
   version (for example `0.2.5`), and merge it.
2. Tag the commit that pull request put on `main` and push the tag:

   ```sh
   git switch main && git pull --ff-only
   git tag v0.2.5 <merge commit>
   git push origin v0.2.5
   ```

The workflow fails without publishing anything if the tag is not `v<semver>`,
`manifest.json` `version` does not match the tag, the tagged commit is not on
`main`, or the release already exists. Do not move or delete a pushed tag; fix `manifest.json`
in a new pull request and tag the next version.

Each release carries `plugin-<os>-<arch>` binaries, `checksums.txt`, and
`plugin.sigstore.json`. To verify a download, check its attestation with the
GitHub CLI, naming the release's tag:

```sh
gh attestation verify plugin-linux-amd64 \
  --repo Prairie-Server/prairie-plugin-requests-seerr \
  --cert-identity https://github.com/Prairie-Server/.github/.github/workflows/plugin-release.yml@refs/heads/main \
  --source-ref refs/tags/vX.Y.Z \
  --deny-self-hosted-runners
```

It confirms that the shared release workflow on its `main` branch built the
binary from that tag of this repository. To check
against the bundle shipped with the release instead of fetching the attestation
from GitHub, add `--bundle plugin.sigstore.json`; `gh` still fetches Sigstore's
trusted root unless you follow GitHub's
[offline verification steps](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/verify-attestations-offline).
Verify before running a downloaded binary.
`sha256sum plugin-linux-amd64` (on macOS, `shasum -a 256 plugin-darwin-arm64`)
must also match the binary's line in `checksums.txt`.
