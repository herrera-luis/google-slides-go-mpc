FROM golang:1.24-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/google-slides-go-mcp .

FROM alpine:3.20

RUN addgroup -S app && adduser -S -G app app && apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=builder /out/google-slides-go-mcp /app/google-slides-go-mcp
COPY config.example.json /app/config.example.json

USER app

ENTRYPOINT ["/app/google-slides-go-mcp"]
