WORK_SPACE=$(cd $(dirname $0)/..; pwd)
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
Release_Version=${Release_Version} # 自定义构建包版本号
Depository_url=${Depository_url}
ApiExporlerDomain_url=${ApiExporlerDomain_url}
ApiExporlerVersion=${ApiExporlerVersion}
##export GO111MODULE=off
export GOPROXY=http://cmc-cd-mirror.rnd.huawei.com/goproxy/
##arm64
bm --action download --name go-bindata --version 3.0.7 --release 105781 --output $WORK_SPACE/
chmod 777 ./go-bindata.arm64
./go-bindata.arm64 -o resource/resource.go -pkg resource metaFile/...

echo "building project windows ..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository_url} -X hwcloudcli/config.ApiExporlerDomain=${ApiExporlerDomain_url} -X hwcloudcli/config.ApiExporlerVersion=${ApiExporlerVersion}" -o hcloud.exe
zip ${Package_NAME}-windows-amd64.zip hcloud.exe
rm -f ./hcloud.exe

echo "building project mac ..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository_url} -X hwcloudcli/config.ApiExporlerDomain=${ApiExporlerDomain_url} -X hwcloudcli/config.ApiExporlerVersion=${ApiExporlerVersion}" -o hcloud
tar zcvf ${Package_NAME}-mac-amd64.tar.gz hcloud
rm -f ./hcloud

echo "building project linux ..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository_url} -X hwcloudcli/config.ApiExporlerDomain=${ApiExporlerDomain_url} -X hwcloudcli/config.ApiExporlerVersion=${ApiExporlerVersion}" -o hcloud
tar zcvf ${Package_NAME}-linux-amd64.tar.gz hcloud
rm -f ./hcloud

echo "building project arm ..."
rm -rf hcloud.syso
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository_url} -X hwcloudcli/config.ApiExporlerDomain=${ApiExporlerDomain_url} -X hwcloudcli/config.ApiExporlerVersion=${ApiExporlerVersion}" -o hcloud
tar zcvf ${Package_NAME}-linux-arm64.tar.gz hcloud
rm -f ./hcloud
echo "build project successful"
##从GOPATH/bin（GOPATH/pkg)拷贝出生成的构建结果，上传软件包使用