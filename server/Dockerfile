# 后端镜像：多阶段构建，运行镜像只含两个二进制（server、seed-tool）和示例剧目。
# 构建（在仓库根目录）：docker build -f server/Dockerfile --build-arg VERSION=$(git rev-parse --short HEAD) -t duanju-server server
FROM golang:1.27-alpine AS build
# 国内服务器构建时可传 --build-arg GOPROXY=https://goproxy.cn,direct
ARG GOPROXY=https://proxy.golang.org,direct
ENV GOPROXY=${GOPROXY}
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X duanju/server/internal/buildinfo.version=${VERSION}" -o /out/server ./cmd/server \
 && CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /out/seed-tool ./cmd/seed

FROM alpine:3.22
# 国内服务器构建时可传 --build-arg APK_MIRROR=mirrors.aliyun.com
ARG APK_MIRROR=
RUN if [ -n "$APK_MIRROR" ]; then sed -i "s#dl-cdn.alpinelinux.org#${APK_MIRROR}#g" /etc/apk/repositories; fi
# tzdata：日志与订单时间按北京时间显示；ca-certificates：调用微信接口需要
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
ENV TZ=Asia/Shanghai
WORKDIR /app
COPY --from=build /out/server /out/seed-tool ./
COPY seed ./seed
RUN mkdir -p /app/data/files && chown -R app /app/data
USER app
EXPOSE 8088
# 配置全部用 APP_ 环境变量传入（见 configs/config.example.yaml），也可以把 config.yaml 挂载到 /app/config.yaml
HEALTHCHECK --interval=30s --timeout=3s --start-period=20s CMD wget -qO- http://127.0.0.1:8088/api/v1/healthz >/dev/null || exit 1
CMD ["./server"]
