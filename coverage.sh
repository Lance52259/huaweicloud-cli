go version
export GO111MODULE=on
export GOPROXY=${Go_Proxy} #按照实际的GOPROXY增加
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

mkdir Coverage-Report
# 开始执行ut 以下展示为多模块情况单模块保留第一个即可
echo "mode: set" > begin.out

echo "--> go test kubernetes"
cd kubernetes # cd 到各个模块下的go.mod所在的目录
go test -tags debug ./... -v -failfast=false -coverprofile=dbops.out -cover > test-output.txt 2>&1
sed -i '1d' dbops.out
cd ..

echo "--> go test utils"
cd utils # cd 到各个模块下的go.mod所在的目录
go test -tags debug ./... -v -failfast=false -coverprofile=dbops.out -cover > test-output.txt 2>&1
sed -i '1d' dbops.out
cd ..


cat begin.out kubernetes/dbops.out utils/dbops.out > Coverage-Report/dbops.out # 上面的结果汇总

cat kubernetes/test-output.txt utils/test-output.txt > Coverage-Report/test-output.txt # 日志输出汇总

  # Dt执行生成.out文件并生成UT的xml文件
cat Coverage-Report/test-output.txt | go-junit-report > Coverage-Report/report.xml

  #将UT执行的xml文件转变为html
junit2html < Coverage-Report/report.xml > Coverage-Report/report.html

  # 全量覆盖率xml
gocov convert Coverage-Report/dbops.out | gocov-xml > Coverage-Report/coverage.xml

  # 全量覆盖率html
gocov convert Coverage-Report/dbops.out | gocov-html > Coverage-Report/index.html

cat Coverage-Report/test-output.txt