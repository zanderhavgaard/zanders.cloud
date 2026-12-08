FROM ghcr.io/getzola/zola:v0.18.0@sha256:a514f95eb320062c4bb5a892d2ef8948bafa71279a45b9d7523d183abcdaa3dd AS zola

COPY . /project
WORKDIR /project
RUN ["zola", "build"]

# static-web-server on a scratch base: one static binary, no shell.
# Security context: UID 10001, read-only root filesystem, all capabilities dropped. So it
# listens on an unprivileged port, runs as a non-root UID by default, and only reads /public.
FROM ghcr.io/static-web-server/static-web-server:2.44.3@sha256:ccf2d666ffe5f8ef2ec96bc40f07757605998c04b78f7d8fdb98a584dd4f5717
USER 10001:10001
ENV SERVER_PORT=8080
EXPOSE 8080
WORKDIR /
COPY --from=zola /project/public /public
