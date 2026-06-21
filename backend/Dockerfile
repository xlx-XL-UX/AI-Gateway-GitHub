FROM docker.m.daocloud.io/oven/bun:1 AS web-builder

WORKDIR /build/web

COPY web/package.json web/bun.lock ./
COPY web/default/package.json ./default/package.json
COPY web/classic/package.json ./classic/package.json
RUN bun install --frozen-lockfile

COPY web/classic ./classic
COPY VERSION /build/VERSION

ENV NODE_OPTIONS=--max-old-space-size=1024
RUN cd classic && VITE_REACT_APP_VERSION=$(cat /build/VERSION) bun run build


FROM docker.m.daocloud.io/library/golang:1.26.1-alpine AS go-builder

ENV GO111MODULE=on \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 \
    GOMAXPROCS=1 \
    GOPROXY=https://goproxy.cn|https://proxy.golang.com.cn|direct \
    GOSUMDB=sum.golang.google.cn

WORKDIR /build

COPY go.mod go.sum ./
RUN for attempt in 1 2 3; do \
      timeout 600 go mod download && exit 0; \
      echo "go mod download attempt ${attempt} failed; retrying" >&2; \
      sleep 5; \
    done; \
    exit 1

COPY . .
COPY --from=web-builder /build/web/classic/dist ./web/classic/dist
COPY --from=web-builder /build/web/classic/dist ./web/default/dist

RUN go build -p 1 -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" -o new-api


FROM docker.m.daocloud.io/library/debian:bookworm-slim

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata wget \
    && rm -rf /var/lib/apt/lists/* \
    && update-ca-certificates

COPY --from=go-builder /build/new-api /new-api
COPY LICENSE NOTICE THIRD-PARTY-LICENSES.md /licenses/

EXPOSE 3000
WORKDIR /data
ENTRYPOINT ["/new-api"]
