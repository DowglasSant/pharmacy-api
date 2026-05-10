FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o pharmacy-api ./cmd/api

FROM scratch
COPY --from=builder /app/pharmacy-api /pharmacy-api
EXPOSE 8080
ENTRYPOINT ["/pharmacy-api"]
