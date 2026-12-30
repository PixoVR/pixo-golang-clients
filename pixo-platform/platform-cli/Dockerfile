FROM golang:1.26.11 as builder

WORKDIR /build

ENV GOPRIVATE=github.com/PixoVR/pixo-golang-clients,github.com/PixoVR/pixo-golang-server-utilities

COPY go.mod go.sum ./
# The token is passed as a header through git's environment, so it is never written into a layer.
RUN --mount=type=secret,id=gh_token,required=true \
    TOKEN=$(cat /run/secrets/gh_token) && \
    GIT_CONFIG_COUNT=1 \
    GIT_CONFIG_KEY_0=http.https://github.com/.extraHeader \
    GIT_CONFIG_VALUE_0="AUTHORIZATION: basic $(printf 'x-access-token:%s' "$TOKEN" | base64 -w0)" \
    go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o pixo platform-cli/main.go


FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /client

COPY --from=builder /build/pixo /usr/bin/pixo

ENTRYPOINT ["/usr/bin/pixo"]
