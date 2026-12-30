# Base images are pinned by tag *and* digest so a rebuild is reproducible and Renovate can
# propose bumps as PRs (see renovate.json). A floating tag is only resolved at build time, and
# builds only run on push to main, so an unpinned base silently goes stale between commits.

# Keep the Go version in step with go.mod and mise.toml; Renovate bumps all three together.
FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
ENV CGO_ENABLED=0
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go vet ./... && go test ./... && go run . -out /public

# static-web-server on a scratch base: one static binary, no shell.
# Security context: UID 10001, read-only root filesystem, all capabilities dropped. So it
# listens on an unprivileged port, runs as a non-root UID by default, and only reads /public.
FROM ghcr.io/static-web-server/static-web-server:2.44.4@sha256:9816c7236b4ff2b591f0866870943efd56887803bf6fd4e7d7195790933b58d9
USER 10001:10001
ENV SERVER_PORT=8080
# Absolute, so it doesn't depend on the working directory.
ENV SERVER_ERROR_PAGE_404=/public/404.html
ENV SERVER_CONFIG_FILE=/sws.toml
EXPOSE 8080
WORKDIR /
COPY sws.toml /sws.toml
COPY --from=build /public /public
