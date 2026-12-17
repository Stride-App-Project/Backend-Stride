# Tahap 1: compile
FROM golang:1-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /server ./cmd/server

# Tahap 2: image kecil untuk dijalankan
FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=build /server /server
EXPOSE 8080
CMD ["/server"]
