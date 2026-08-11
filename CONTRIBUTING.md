# Contributing to NimoOS-MessageBus

The event bus: services publish events and actions here, and it delivers them
to subscribers over WebSocket and Socket.IO.

## Getting it to build

```bash
git clone https://github.com/NimoTech/NimoOS-MessageBus.git
cd NimoOS-MessageBus
CGO_ENABLED=0 go build ./...
```

That is the whole thing. No sibling checkouts, no code generation step.

It used to need both. `go.mod` carried
`replace github.com/NimoTech/NimoOS-Common => ../NimoOS-Common`, so a lone
clone stopped at `replacement directory ../NimoOS-Common does not exist`, and
`codegen/` was gitignored, so the next error was `no required module provides
package .../codegen`. NimoOS-Common is an ordinary published module now and the
generated code is committed.

### If you are also changing NimoOS-Common

Building against a local checkout of it is a
[Go workspace](https://go.dev/ref/mod#workspaces), not a `replace` directive.
Put a `go.work` beside the two repositories:

```
your-workspace/
├── go.work            # go work init ./NimoOS-Common ./NimoOS-MessageBus
├── NimoOS-Common/
└── NimoOS-MessageBus/
```

Your local NimoOS-Common then takes effect immediately, with no tagging and no
version bump. Do not commit `go.work` — it belongs to your machine, and CI
deliberately runs without one so that it builds the same way a contributor's
clone does.

Once your NimoOS-Common change is merged and tagged, bump the `require` line
here to the new version. Until you do, this repository's CI still builds
against the published version and will fail on anything that needs the new
code — which is the intended signal, not a problem to work around.

## Changing the API

Edit the OpenAPI spec in `api/` first, then re-run `go generate ./...`. Never
hand-edit anything under `codegen/` — it is regenerated and your change will
disappear.

## Sign your commits

Every commit needs a `Signed-off-by` line, certifying the
[Developer Certificate of Origin](https://developercertificate.org/):

```bash
git commit -s -m "your message"
```

The DCO check fails a pull request without it. If you forgot on the last commit:

```bash
git commit --amend -s --no-edit && git push --force-with-lease
```

## What CI checks

`go build`, `go vet` and `go test` with `CGO_ENABLED=0` — this service is pure
Go.

It also re-runs `go generate` and fails if `codegen/` changes. That catches
generated code which no longer matches the spec it came from, whether because
the spec was edited without regenerating or because the generated file was
edited by hand.

## Licence

Apache-2.0. By contributing you agree your work is licensed under it. See
[`LICENSE`](./LICENSE) and [`NOTICE`](./NOTICE).
