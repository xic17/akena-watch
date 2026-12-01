# Akena Watch — imagen para Cloudflare Containers (y Docker en general).
# Multi-stage: compilación Go estática + runtime Alpine mínimo.

# ---- etapa de compilación ----
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/akena-watch .

# ---- etapa de runtime ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates fuse curl bash tzdata

# Adaptador FUSE para montar buckets R2 (persistencia en Cloudflare Containers).
# La versión está fijada y el checksum se verifica antes de extraer: así una
# release nueva o un tarball alterado no entra en la imagen por sorpresa.
# Sin credenciales R2 el montaje se omite y /data es un directorio normal.
ARG TIGRISFS_VERSION=1.2.4
RUN ARCH=$(uname -m) && \
    if [ "$ARCH" = "x86_64" ]; then ARCH="amd64"; fi && \
    if [ "$ARCH" = "aarch64" ]; then ARCH="arm64"; fi && \
    case "$ARCH" in \
      amd64) SUM="94e5e73df98186c87aec9e8bb1338fdbc92915f00f98cd3508f8f2f40764159a" ;; \
      arm64) SUM="14c07933aa7fa6916c9ee2eff7dcbce03208c90b524df868e8a16ecfd6ad61b8" ;; \
      *) echo "arquitectura no soportada: $ARCH" >&2; exit 1 ;; \
    esac && \
    curl -fsSL "https://github.com/tigrisdata/tigrisfs/releases/download/v${TIGRISFS_VERSION}/tigrisfs_${TIGRISFS_VERSION}_linux_${ARCH}.tar.gz" -o /tmp/tigrisfs.tar.gz && \
    echo "${SUM}  /tmp/tigrisfs.tar.gz" | sha256sum -c - && \
    tar -xzf /tmp/tigrisfs.tar.gz -C /usr/local/bin/ && \
    rm /tmp/tigrisfs.tar.gz && \
    chmod +x /usr/local/bin/tigrisfs

COPY --from=build /out/akena-watch /usr/local/bin/akena-watch
COPY deploy/startup.sh /startup.sh
RUN chmod +x /startup.sh

ENV AKENA_DATA_DIR=/data
ENV AKENA_BIND=0.0.0.0
ENV AKENA_PORT=8080

EXPOSE 8080
CMD ["/startup.sh"]
