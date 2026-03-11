# 构建前端
FROM node:20-alpine AS frontend
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci --omit=dev 2>/dev/null || npm install --omit=dev
COPY web/ .
RUN npm run build

# 构建后端并运行
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /lightnote ./cmd/server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /lightnote .
COPY --from=frontend /app/web/dist ./web/dist
ENV HTTP_PORT=8080
ENV DATA_DIR=/data
VOLUME /data
EXPOSE 8080
CMD ["./lightnote"]
