FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /service-a ./cmd/server

FROM alpine:3.18
COPY --from=builder /service-a /service-a
EXPOSE 8080
ENTRYPOINT ["/service-a"]
