export GO111MODULE=on
export GONOSUMDB=*
export GOSUMB=off
export GOMODCACHE=/home/admin/go_workspace
export CGO_ENABLED=0
export CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv"
go version
go build -buildmode=pie -ldflags "-s -bindnow" -o hcloud cmd/hcloud/main.go
strip hcloud