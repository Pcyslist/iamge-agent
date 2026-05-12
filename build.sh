#!/bin/bash
# ------------------- Linux/macOS部分 -------------------
set -eo pipefail
export GO111MODULE=on
GOLANGCI_VERSION="v1.64.8"

echo "config golangci-lint"
if ! command -v golangci-lint &> /dev/null; then
    echo "golangci-lint 未安装，开始安装 ${GOLANGCI_VERSION} ..."

    # 安装指定版本
    go install github.com/golangci/golangci-lint/cmd/golangci-lint@${GOLANGCI_VERSION}

    # 检查是否安装成功
    if ! command -v golangci-lint &> /dev/null; then
        echo "❌ 安装失败，请检查 Go 环境变量（GOPATH/bin 是否在 PATH 中）"
        exit 1
    fi

    echo "✅ golangci-lint 安装完成"
else
    echo "✅ golangci-lint 已安装，版本：$(golangci-lint --version)"
fi

go build -ldflags="-w -s" -o main ./cmd/agent/main.go


echo "config go proxy..."
go env -w GOPROXY=http://cloudartifact.ipd.hihonor.com/artifactory/go-remote/

go env -w GOSUMDB=off 
echo "sync depence mode..."
go mod tidy -v
go fmt ./...
go vet ./...
# golangci-lint run
if [ $? -ne 0 ]; then
    echo "❌ **golang-lint check error**"
    exit 1  # 返回非零状态码表示失败
fi
echo "compile..."
go build -ldflags="-w -s" -o main ./cmd/agent/main.go
if [ $? -ne 0 ]; then
    echo "❌ **编译失败**"
    exit 1  # 返回非零状态码表示失败
fi

echo "✅ 编译成功"
exit 0