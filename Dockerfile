# syntax=docker/dockerfile:1
FROM golang:1.26-alpine@sha256:f23e8b227fb4493eabe03bede4d5a32d04092da71962f1fb79b5f7d1e6c2a17f AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -o /agent-bin ./cmd/agent

FROM gcr.io/distroless/static-debian12@sha256:9c346e4be81b5ca7ff31a0d89eaeade58b0f95cfd3baed1f36083ddb47ca3160
COPY --from=builder /agent-bin /agent
ENTRYPOINT ["/agent"]
