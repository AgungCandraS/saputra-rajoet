# Build stage
FROM golang:1.23-alpine AS builder

WORKDIR /src
RUN apk add --no-cache git ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/server ./cmd/server

# Runtime stage
FROM alpine:3.20

WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata
ENV TZ=Asia/Jakarta

COPY --from=builder /out/server /app/server
COPY data /app/data

ENV PORT=8080
ENV DATA_DIR=/app/data
ENV APP_ENV=production

EXPOSE 8080
USER nobody
CMD ["/app/server"]
