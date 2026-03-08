FROM golang:1.26-alpine

RUN apk add --no-cache git

# Install air for hot reload
RUN go install github.com/air-verse/air@latest

WORKDIR /app

CMD ["air", "-c", ".air.toml"]