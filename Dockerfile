FROM golang:1.24-alpine AS builder
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags "-s -w" -o /out/crawlforge ./cmd/crawlforge

FROM alpine:3.21
RUN apk add --no-cache ca-certificates && adduser -D -H -u 10001 crawlforge
WORKDIR /app
COPY --from=builder /out/crawlforge /usr/local/bin/crawlforge
RUN mkdir -p /data && chown crawlforge:crawlforge /data
USER crawlforge
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["crawlforge"]
CMD ["serve", "--addr", "0.0.0.0:8080", "--data", "/data", "--seed-demo"]
