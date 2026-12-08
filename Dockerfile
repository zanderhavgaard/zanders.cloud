# Base images are pinned by tag *and* digest so a rebuild is reproducible and Renovate can
# propose bumps as PRs (see renovate.json). A floating tag is only resolved at build time, and
# builds only run on push to main, so an unpinned base silently goes stale between commits.

# Keep the Go version in step with go.mod and mise.toml; Renovate bumps all three together.
FROM golang:1.27.4-alpine@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS build
ENV CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go vet ./... && go test ./... && go run . -out /public

# static-web-server on a scratch base: one static binary, no shell.
# Security context: UID 10001, read-only root filesystem, all capabilities dropped. So it
# listens on an unprivileged port, runs as a non-root UID by default, and only reads /public.
FROM ghcr.io/static-web-server/static-web-server:2.44.3@sha256:ccf2d666ffe5f8ef2ec96bc40f07757605998c04b78f7d8fdb98a584dd4f5717
USER 10001:10001
ENV SERVER_PORT=8080
# Absolute, so it doesn't depend on the working directory.
ENV SERVER_ERROR_PAGE_404=/public/404.html
ENV SERVER_CONFIG_FILE=/sws.toml
EXPOSE 8080
WORKDIR /
COPY sws.toml /sws.toml
COPY --from=build /public /public
