# 多架构构建 Dockerfile
# 支持 linux/amd64 和 linux/arm64

FROM --platform=$BUILDPLATFORM golang:1.25-alpine AS builder

ARG TARGETOS
ARG TARGETARCH

WORKDIR /app
COPY . .
RUN export GOPROXY=https://goproxy.cn,direct && go mod download
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o closegist ./cmd

FROM alpine:latest

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.aliyun.com/g' /etc/apk/repositories && \
    apk add --no-cache tzdata
ENV TZ=Asia/Shanghai

WORKDIR /app
COPY --from=builder /app/closegist .
COPY --from=builder /app/cmd/web/templates ./web/templates

EXPOSE 6158
CMD ["./closegist"]
