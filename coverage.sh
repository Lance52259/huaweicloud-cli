go version
export GO111MODULE=on
export GOPROXY=https://cmc.centralrepo.rnd.huawei.com/go,https://cmc.centralrepo.rnd.huawei.com/cbu-go,https://mirrors.tools.huawei.com/goproxy,https://cmc.centralrepo.rnd.huawei.com/artifactory/go-central-repo,direct #按照实际的GOPROXY增加
export GONOSUMDB=*


# 安装 gocov gocov-xml gocov-html 别删
go mod tidy
#gocov版本与go版本密切相关,建议先社区查询版本兼容性https://pkg.go.dev/github.com
# go1.20版本gocov使用v1.1.0
go install github.com/axw/gocov/gocov@v1.1.0
go install github.com/AlekSi/gocov-xml@latest
go install github.com/matm/gocov-html/cmd/gocov-html@latest
go install github.com/jstemmer/go-junit-report@latest
go install github.com/alexec/junit2html@latest
export PATH=$PATH:/root/go/bin/:/usr/local/go/bin

go mod tidy
echo "var UnsafeDefaultTemplateFuncs = defaultTemplateFuncs" >>/opt/buildtools/go_workpace/pkg/mod/github.com/cheggaaa/pb/v3@v3.1.4/template.go

mkdir Coverage-Report
# 开始执行ut
echo "--> go test --"
go test -tags debug ./... -v -failfast=false -coverprofile=dbops.out -cover > Coverage-Report/test-output.txt 2>&1
sed -i '1d' dbops.out

# Dt执行生成.out文件并生成UT的xml文件
cat Coverage-Report/test-output.txt | go-junit-report > Coverage-Report/report.xml

#将UT执行的xml文件转变为html
junit2html < Coverage-Report/report.xml > Coverage-Report/report.html

# 全量覆盖率xml
gocov convert dbops.out | gocov-xml > Coverage-Report/coverage.xml

# 全量覆盖率html
gocov convert dbops.out | gocov-html > Coverage-Report/index.html

cat Coverage-Report/test-output.txt