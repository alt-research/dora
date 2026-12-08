# syntax=docker/dockerfile:1@sha256:572cebbc2b15e6f84c077742952674889cb63cd5e9b80abdffcbe587b6f19183
# node build env
FROM node:22.23.2 AS node-env
WORKDIR /app
COPY ui-package/package.json ui-package/package-lock.json /app/
RUN npm ci
COPY ui-package /app
RUN npm run build

# go build env
FROM golang:1.26.11 AS go-env
COPY go.mod go.sum /src/
COPY go-eth2-client /src/go-eth2-client/
COPY pq-go-eth2-client /src/pq-go-eth2-client/
WORKDIR /src
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=node-env /app/dist /src/ui-package/dist
ARG TARGETOS
ARG TARGETARCH
ARG release=
ARG SOURCE_REVISION
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    if [ -n "$SOURCE_REVISION" ]; then \
      test "${#SOURCE_REVISION}" = 40 \
      && case "$SOURCE_REVISION" in *[!0-9a-f]*) exit 1;; esac \
      && test "$release" = "$SOURCE_REVISION" \
      && GOMAXPROCS=2 GOMEMLIMIT=768MiB make build VERSION="$SOURCE_REVISION" RELEASE="$release" GOOS="$TARGETOS" GOARCH="$TARGETARCH"; \
    else \
      GOMAXPROCS=2 GOMEMLIMIT=768MiB make build RELEASE="$release" GOOS="$TARGETOS" GOARCH="$TARGETARCH"; \
    fi

# final stage
FROM debian:stable-slim
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && apt-get clean && rm -rf /var/lib/apt/lists/*
RUN update-ca-certificates
COPY --from=go-env /src/bin /app
ARG SOURCE_REVISION
ARG PQ_PROFILE=pq8288-87000095-sighash-v1
LABEL org.opencontainers.image.revision="${SOURCE_REVISION}" \
      org.eth2030.pq.profile="${PQ_PROFILE}"
EXPOSE 8080
ENTRYPOINT ["./dora-explorer"]
CMD []
