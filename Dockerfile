FROM golang:1.22-alpine AS builder

WORKDIR /app

RUN apk add --no-cache git

COPY go.mod go.sum* ./
RUN if [ -f go.sum ]; then go mod download; else go mod tidy; fi

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o payslip-renamer ./cmd/server

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

RUN addgroup -g 1000 appuser && adduser -D -u 1000 -G appuser appuser

WORKDIR /app

COPY --from=builder /app/payslip-renamer .
COPY --from=builder /app/web/templates ./web/templates

RUN chown -R appuser:appuser /app

USER appuser

EXPOSE 8099

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD wget --quiet --tries=1 --spider http://localhost:8099/health || exit 1

ENV PORT=8099 \
    MAX_UPLOAD_SIZE=524288000 \
    MAX_PROCESSING_TIME=300

CMD ["./payslip-renamer"]
