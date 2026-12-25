# syntax=docker/dockerfile:1

FROM golang:1.22-alpine AS build
WORKDIR /src

COPY go.mod ./
COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/search .

FROM alpine:3.20
RUN adduser -D -H -u 65532 -s /sbin/nologin appuser \
    && apk add --no-cache ca-certificates

COPY --from=build /out/search /usr/local/bin/search

USER appuser
EXPOSE 8080
ENV LISTEN_ADDR=:8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["/usr/local/bin/search", "-healthcheck"]
ENTRYPOINT ["/usr/local/bin/search"]
