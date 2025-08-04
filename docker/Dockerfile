FROM golang:1.21-alpine AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download 2>/dev/null || true
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o infradoc cmd/infradoc/main.go

FROM python:3.11-slim
RUN apt-get update && apt-get install -y graphviz git curl && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=go-builder /app/infradoc /usr/local/bin/infradoc
COPY python/ /app/python/
RUN pip install --no-cache-dir -r /app/python/requirements.txt
COPY web/ /app/web/
COPY templates/ /app/templates/
RUN mkdir -p /app/diagrams /app/docs /app/example
RUN useradd -m -u 1000 infradoc && chown -R infradoc:infradoc /app
USER infradoc
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8080/health || exit 1
EXPOSE 8080
ENTRYPOINT ["infradoc"]
