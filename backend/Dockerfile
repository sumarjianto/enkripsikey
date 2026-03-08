# Build Stage
FROM alpine:edge AS builder
RUN sed -i 's/https/http/g' /etc/apk/repositories
RUN apk update && apk add --no-cache go build-base

WORKDIR /app

# Copy go mod and download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code
COPY . .

# Ensure mod is tidy for the builder's Go version
RUN go mod tidy

# Build the binary using static linking for smaller image size
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o main .

# Run Stage
FROM alpine:latest

WORKDIR /app

# Install CA certificates to make secure HTTPS/API requests
RUN sed -i 's/https/http/g' /etc/apk/repositories
RUN apk update && apk --no-cache add ca-certificates

# Copy the Pre-built binary file from the previous stage
COPY --from=builder /app/main .

EXPOSE 8080

CMD ["./main"]
