export GO111MODULE=on
export GONOSUMDB=*
export GOSUMB=off
export GOPROXY=${goproxy}
export CGO_ENABLED=0
export CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv"
go build -buildmode=pie -ldflags "-linkmode=external -extldflags '-Wl,-z,now'" -o  hcloud cmd/hcloud/main.go
strip hcloud