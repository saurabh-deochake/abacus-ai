FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go/go.mod go/go.sum ./
RUN go mod download

COPY go/ ./go/

RUN cd go && go build -o /app/server ./cmd/server/

FROM alpine:latest

RUN addgroup -S appgroup && adduser -S appuser -G appgroup

COPY --from=builder /app/server /usr/local/bin/server

USER appuser

EXPOSE 8080

CMD ["server"]
