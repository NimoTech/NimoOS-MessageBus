# Contributing to NimoOS-MessageBus

The event bus: services publish events and actions here, and it delivers them
to subscribers over WebSocket and Socket.IO.

## Getting it to build

A lone clone of this repository **will not build**. Two things are missing from
it, both on purpose, and neither failure says so:

```
main.go:18:2: github.com/NimoTech/NimoOS-Common@v0.4.4-alpha2:
              replacement directory ../NimoOS-Common does not exist
```

**1. It needs NimoOS-Common as a sibling.** `go.mod` redirects
`github.com/NimoTech/NimoOS-Common` to `../NimoOS-Common`, so the version number
next to it is decorative — the build always uses the checkout beside it, never a
published module version. Clone both into the same parent directory:

```
your-workspace/
├── NimoOS-Common/
└── NimoOS-MessageBus/
```

**2. The generated API code is not committed.** `codegen/` is gitignored, so a
fresh clone has no generated server or client and stops with
`no required module provides package .../codegen`. Generate it first:

```bash
git clone https://github.com/NimoTech/NimoOS-Common.git
git clone https://github.com/NimoTech/NimoOS-MessageBus.git
cd NimoOS-MessageBus
go generate ./...          # must run before the first build
CGO_ENABLED=0 go build ./...
```

This repository has to be generated **before** the other NimoOS services: several
of them read `api/message_bus/openapi.yaml` from here during their own
`go generate`.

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
Go. CI runs `go generate` first, for the reason above.

## Licence

Apache-2.0. By contributing you agree your work is licensed under it. See
[`LICENSE`](./LICENSE) and [`NOTICE`](./NOTICE).
