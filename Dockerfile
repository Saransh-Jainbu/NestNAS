# syntax=docker/dockerfile:1
# NestNAS in a container. Build: docker build -t nestnas .   (see "Docker" in docs/GUIDE.md)

FROM --platform=$BUILDPLATFORM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
ARG TARGETOS TARGETARCH TARGETVARIANT
ARG VERSION=docker
WORKDIR /src
COPY . .
# No cgo and no third-party modules: one static file, cross-compiled for the target platform.
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags "-s -w -X main.version=$VERSION" -o /out/nestnas .

FROM alpine:3.23@sha256:469c9ea410b9215eaee7976ba6c0639039b444be8e5d638f7abbada189971eb2
# ffmpeg lets Movies play MKV, AVI and other formats browsers can't; ca-certificates is for the
# optional photo-search model download, Let's Encrypt and update checks.
RUN apk add --no-cache ca-certificates tzdata ffmpeg \
 && addgroup -g 1000 -S nestnas \
 && adduser -u 1000 -S -G nestnas -h /data nestnas \
 && mkdir -p /config /data \
 && chown nestnas:nestnas /config /data
COPY --from=build /out/nestnas /usr/local/bin/nestnas

# /config holds the settings, certificates and encryption key file; /data is HOME, so the setup
# screen's default storage folder (~/NestNAS-Storage) lands inside the volume.
ENV NESTNAS_HOME=/config HOME=/data
USER nestnas
VOLUME ["/config", "/data"]
# 8443: the dashboard over HTTPS. 8081: the certificate page for new devices.
# The plain-HTTP port (8080) is deliberately reachable only from inside the container.
EXPOSE 8443 8081
HEALTHCHECK --interval=60s --timeout=5s --start-period=30s \
  CMD wget -q -O /dev/null "http://127.0.0.1:${NESTNAS_PORT:-8080}/api/status" || exit 1
ENTRYPOINT ["nestnas"]
CMD ["serve"]
