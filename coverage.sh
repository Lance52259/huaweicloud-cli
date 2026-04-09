#!/bin/bash

go version
export GO111MODULE=on
export GOPROXY=${Go_Proxy}
export GONOSUMDB=*


# 安装 gocov gocov-xml gocov-html
go mod tidy
# gocov版本与go版本密切相关,建议先社区查询版本兼容性https://pkg.go.dev/github.com
go install github.com/axw/gocov/gocov@v1.1.0
go install github.com/AlekSi/gocov-xml@v1.1.0
go install github.com/matm/gocov-html/cmd/gocov-html@v1.4.0
go install github.com/jstemmer/go-junit-report@v1.0.0
go install github.com/vakenbolt/go-test-report@v0.9.3
go install github.com/alexec/junit2html@v0.1.0
go install github.com/vakenbolt/go-test-report@v0.9.3
export PATH=$PATH:/root/go/bin/:/usr/local/go/bin
export GOMODCACHE=/home/admin/go_workspace
go mod tidy
chmod -R 755 /home/admin
echo "var UnsafeDefaultTemplateFuncs = defaultTemplateFuncs" >>/home/admin/go_workspace/github.com/cheggaaa/pb/v3@v3.1.4/template.go
mkdir Coverage-Report
# 开始执行ut
echo "-- go test --"
go test -tags debug ./... -v -failfast=false -coverprofile=Coverage-Report/dbops.out -cover > Coverage-Report/test-output.txt 2>&1

# Dt执行生成.out文件并生成UT的xml文件
cat Coverage-Report/test-output.txt | go-junit-report > Coverage-Report/report.xml

#将UT执行的xml文件转变为html
junit2html < Coverage-Report/report.xml > Coverage-Report/report.html

# 全量覆盖率xml
gocov convert Coverage-Report/dbops.out | gocov-xml > Coverage-Report/coverage.xml

# 全量覆盖率html
gocov convert Coverage-Report/dbops.out | gocov-html > Coverage-Report/index.html

cat Coverage-Report/test-output.txt