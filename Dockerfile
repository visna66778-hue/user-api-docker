# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build

WORKDIR /src

# Download modules separately so Docker can cache this layer.
COPY go-server/go.mod ./go.mod
RUN go mod download

COPY go-server/ ./
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/user-api \
    ./cmd/user-api
RUN mkdir -p /out/data

FROM scratch

COPY --from=build --chown=65532:65532 /out/user-api /user-api
COPY --from=build --chown=65532:65532 /out/data /data

ENV SERVER_ADDRESS=0.0.0.0:8080 \
    DATABASE_PATH=/data/test.db

USER 65532:65532
VOLUME ["/data"]
EXPOSE 8080

ENTRYPOINT ["/user-api"]
