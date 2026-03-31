# NimoOS-MessageBus

[![Go Reference](https://pkg.go.dev/badge/github.com/NimoTech/NimoOS-MessageBus.svg)](https://pkg.go.dev/github.com/NimoTech/NimoOS-MessageBus) [![Go Report Card](https://goreportcard.com/badge/github.com/NimoTech/NimoOS-MessageBus)](https://goreportcard.com/report/github.com/NimoTech/NimoOS-MessageBus) [![goreleaser](https://github.com/NimoTech/NimoOS-MessageBus/actions/workflows/release.yml/badge.svg)](https://github.com/NimoTech/NimoOS-MessageBus/actions/workflows/release.yml) [![codecov](https://codecov.io/gh/NimoTech/NimoOS-MessageBus/branch/main/graph/badge.svg?token=U4S4ZSZAL9)](https://codecov.io/gh/NimoTech/NimoOS-MessageBus)

Message bus accepts events and actions from various sources and delivers them to subscribers.

See [openapi.yaml](./api/message_bus/openapi.yaml) for API specification.




## publish api to npm

### edit version in package.json

### run
```bash
yarn

yarn start
```

### publish

Manual publish
```bash
yarn publish
```

Auto publish
```bash 
git push origin dev**
```