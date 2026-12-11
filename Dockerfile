FROM node:24-trixie-slim AS web-build
ARG BUILD_TIME
WORKDIR /src/web

COPY web/package*.json ./
RUN npm ci

COPY web/ ./
RUN BUILD_TIME="${BUILD_TIME:-$(TZ=Etc/GMT-8 date '+%Y.%m.%d %H:%M')}" && \
    VITE_BUILD_TIME="${BUILD_TIME}" npm run build

FROM --platform=$BUILDPLATFORM tonistiigi/xx AS xx

FROM --platform=$BUILDPLATFORM debian:13 AS makemkv-build
ARG TARGETPLATFORM
ARG MAKEMKV_VERSION=2.1.0
ARG MAKEMKV_OSS_URL=https://www.makemkv.com/download/makemkv-oss-${MAKEMKV_VERSION}.tar.gz
ARG MAKEMKV_BIN_URL=https://www.makemkv.com/download/makemkv-bin-${MAKEMKV_VERSION}.tar.gz
COPY --from=xx / /
COPY deps /deps
COPY docker/makemkv-build /build
RUN /build/build.sh "${MAKEMKV_OSS_URL}" "${MAKEMKV_BIN_URL}"
RUN xx-verify \
    /opt/makemkv/bin/makemkvcon \
    /opt/makemkv/lib/libmakemkv.so.1 \
    /opt/makemkv/lib/libdriveio.so.0 \
    /opt/makemkv/lib/libmmbd.so.0

FROM --platform=$BUILDPLATFORM golang:1.26-trixie AS go-build
ARG TARGETOS
ARG TARGETARCH
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH} go build -o /out/server ./cmd/server

FROM debian:trixie-slim AS runtime
WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    wget \
    sed \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /etc/apt/keyrings && \
    wget -O /etc/apt/keyrings/gpg-pub-moritzbunkus.gpg https://mkvtoolnix.download/gpg-pub-moritzbunkus.gpg && \
    printf '%s\n' \
      'deb [signed-by=/etc/apt/keyrings/gpg-pub-moritzbunkus.gpg] https://mkvtoolnix.download/debian/ trixie main' \
      > /etc/apt/sources.list.d/mkvtoolnix.list && \
    apt-get update && \
    apt-get install -y --no-install-recommends mkvtoolnix && \
    rm -f /usr/bin/mkvmerge /usr/bin/mkvextract /usr/bin/mkvinfo /usr/bin/xyzvc_dump /usr/bin/bluray_dump /usr/bin/hevcc_dump /usr/bin/ebml_validator && \
    rm -rf /var/lib/apt/lists/*

ENV APP_DATA_DIR=/app/data \
    BD_INPUT_DIR=/bd_input \
    REMUX_OUTPUT_DIR=/remux \
    LISTEN_ADDR=:8080 \
    LANG=C.UTF-8 \
    LC_ALL=C.UTF-8 \
    LANGUAGE=C.UTF-8

COPY --from=go-build /out/server /app/server
COPY --from=web-build /src/web/dist /app/web/dist
COPY --from=makemkv-build /opt/makemkv /opt/makemkv
COPY docker/makemkv/bin/makemkv-update-beta-key /opt/makemkv/bin/makemkv-update-beta-key
COPY docker/makemkv/bin/makemkv-set-key /opt/makemkv/bin/makemkv-set-key
COPY docker/makemkv/defaults/settings.conf /defaults/settings.conf
COPY docker/makemkv/defaults/nocore.mmcp.xml /defaults/nocore.mmcp.xml
COPY docker/makemkv/defaults/guiserver-direct.mmcp.xml /defaults/guiserver-direct.mmcp.xml
COPY docker/entrypoint.sh /usr/local/bin/docker-entrypoint.sh

RUN chmod 755 \
      /usr/local/bin/docker-entrypoint.sh \
      /opt/makemkv/bin/makemkv-update-beta-key \
      /opt/makemkv/bin/makemkv-set-key && \
    mkdir -p /app/data /bd_input /remux /config /config/data /defaults /usr/share && \
    ln -sfn /opt/makemkv/share/MakeMKV /usr/share/MakeMKV && \
    touch /var/log/makemkv-beta-key.log

VOLUME ["/config"]

EXPOSE 8080

CMD ["/usr/local/bin/docker-entrypoint.sh"]
