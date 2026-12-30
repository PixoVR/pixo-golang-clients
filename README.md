![Pixo logo](pixo-platform/platform-cli/assets/logo.png)

# Pixo Golang SDKs
A collection of Golang clients to interact with common external services.

## SDKs

- [Pixo Platform SDK](pixo-platform/README.md)
- [VertexAI SDK](vertex-ai/README.md)


### Install

```bash
# Pixo Platform SDK
go get github.com/PixoVR/pixo-golang-clients/pixo-platform@latest

# VertexAI SDK
go get github.com/PixoVR/pixo-golang-clients/vertex-ai@latest
```

## Private Go modules

`pixo-golang-clients` and `pixo-golang-server-utilities` are private. Sign in with `gh auth login`, then run once:

```bash
go env -w GOPRIVATE="$(go env GOPRIVATE),github.com/PixoVR/pixo-golang-clients,github.com/PixoVR/pixo-golang-server-utilities"
gh auth setup-git
```

The `make` targets that build Docker images pass your `gh` token to the build. CI and Cloud Build use the `pixo-go-modules-read` GitHub App.
