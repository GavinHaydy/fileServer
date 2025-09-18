# 使用最小镜像
FROM scratch

WORKDIR /app

# 复制本地编译好的二进制
COPY gavinFileServer .

# 复制 file 文件夹（可选，如果 Go 代码会写入文件）
COPY file ./file

EXPOSE 80

ENTRYPOINT ["./gavinFileServer"]
