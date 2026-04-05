FROM golang:1.26-alpine AS builder

RUN apk add --no-cache git
ENV GOPROXY=direct

RUN go install github.com/pressly/goose/v3/cmd/goose@latest

FROM alpine:3.20

RUN apk add --no-cache postgresql-client
COPY --from=builder /go/bin/goose /usr/bin/goose
COPY ./migrations /migrations
WORKDIR /migrations
