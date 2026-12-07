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
RUN go mod download
COPY . .
COPY --from=node-env /app/dist /src/ui-package/dist
ARG TARGETOS
ARG TARGETARCH
ARG release=
RUN GOMAXPROCS=2 GOMEMLIMIT=768MiB make build RELEASE=$release GOOS=$TARGETOS GOARCH=$TARGETARCH

# final stage
FROM debian:stable-slim
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && apt-get clean && rm -rf /var/lib/apt/lists/*
RUN update-ca-certificates
COPY --from=go-env /src/bin /app
ARG SOURCE_REVISION
LABEL org.opencontainers.image.revision="${SOURCE_REVISION}" \
      org.eth2030.pq.profile="pq8288-87000095-sighash-v1"
EXPOSE 8080
ENTRYPOINT ["./dora-explorer"]
CMD []
