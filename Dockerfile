# Build stage
FROM golang:1.22-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /goide .

# Runtime stage
FROM golang:1.22-alpine

RUN apk add --no-cache git

# Install gopls
RUN go install golang.org/x/tools/gopls@latest

# Create workspace directory
RUN mkdir -p /workspace

# Copy built binary and frontend
COPY --from=builder /goide /app/goide
COPY frontend/ /app/frontend/

# Seed workspace with a starter Go project
RUN mkdir -p /workspace && \
    cd /workspace && \
    go mod init playground && \
    printf 'package main\n\nimport "fmt"\n\nfunc main() {\n\tfmt.Println("Hello from goIDE!")\n}\n' > main.go

EXPOSE 8080

WORKDIR /app
CMD ["/app/goide", "-addr", ":8080", "-dir", "/workspace"]
