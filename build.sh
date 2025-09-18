# 生成 Linux 下的静态二进制
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o gavinFileServer main.go

#CGO_ENABLED=0：禁用 cgo，保证静态链接
#
#GOOS=linux：生成 Linux 可执行文件
#
#GOARCH=amd64：x86_64 架构
#
#-o server：生成的文件名