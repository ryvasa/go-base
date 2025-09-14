FROM golang:1.24.4-alpine AS dev

# Install git (beberapa dependency Go perlu git)
RUN apk add --no-cache git curl bash

# Install Air untuk hot reload
RUN go install github.com/air-verse/air@latest

# Set working directory
WORKDIR /app

# Expose port
EXPOSE 8080

# Default command → pakai Air
CMD ["air", "-c", ".air.toml"]
