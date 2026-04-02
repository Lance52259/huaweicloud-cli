export GO111MODULE=on
export GONOSUMDB=*
export GOSUMB=off
export GOMODCACHE=/admin/go_workspace
export GOPROXY=${goproxy}
export CGO_ENABLED=0
export CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv"
// obsutil 修改了依赖包
go mod tidy

echo "var UnsafeDefaultTemplateFuncs = defaultTemplateFuncs" >>/admin/go_workspace/cache/download/github.com/cheggaaa/pb/v3@v3.1.4/template.go

go build -buildmode=pie -ldflags "-linkmode=external -extldflags '-Wl,-z,now'" -o  hcloud cmd/hcloud/main.go
strip hcloud