# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
RUN apk add --no-cache git ca-certificates
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /stackos ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=build /stackos /usr/local/bin/stackos
COPY sql/ sql/
COPY catalog/ catalog/
COPY api/openapi.yaml api/openapi.yaml
ENV STACKOS_DATA_DIR=/data
ENV STACKOS_BIND=:8080
EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["stackos"]
