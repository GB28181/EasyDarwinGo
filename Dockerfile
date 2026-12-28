FROM golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o easydarwin .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /app/easydarwin .
COPY --from=builder /app/www ./www
COPY --from=builder /app/easydarwin.ini .

EXPOSE 10008 8554
VOLUME ["/data"]

HEALTHCHECK --interval=30s --timeout=5s CMD wget -qO- http://localhost:10008/healthz || exit 1

CMD ["./easydarwin"]
