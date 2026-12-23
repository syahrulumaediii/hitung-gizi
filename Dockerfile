FROM golang:1.26-alpine AS builder
WORKDIR /src/backend

COPY backend/go.mod backend/go.sum ./
RUN go mod download

COPY backend/ .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/server ./cmd/server

FROM alpine:3.21
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app/backend

COPY --from=builder /out/server ./server
COPY frontend /app/frontend

EXPOSE 8000
CMD ["./server"]
