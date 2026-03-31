FROM golang:1.25-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags='-s -w' -o /out/shortener ./cmd/shortener

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=builder /out/shortener /app/shortener
COPY --from=builder /src/migrations /app/migrations
EXPOSE 8080
ENTRYPOINT ["/app/shortener"]
