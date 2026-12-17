FROM golang:1.27.5-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /search_app ./search_service/cmd/main.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /search_app .
EXPOSE 8082
CMD ["./search_app"]