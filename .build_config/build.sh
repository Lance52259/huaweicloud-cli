WORK_SPACE=$(cd $(dirname $0)/..; pwd)
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
Release_Version=${Release_Version} # 自定义构建包版本号
export GO111MODULE=off
export GOPROXY=http://cmc-cd-mirror.rnd.huawei.com/goproxy/
mkdir -p /tmp/hwcloudcli
cp -rf * /tmp/hwcloudcli/
mkdir -p gopath/src
export GOPATH=$WORK_SPACE/gopath
cp -rf /tmp/hwcloudcli/golib/* $GOPATH/src
rm -rf /tmp/hwcloudcli/golib
cp -rf  /tmp/hwcloudcli gopath/src/

cd $GOPATH/src/github.com/jteeuwen/go-bindata/go-bindata
go build -o $GOPATH/src/hwcloudcli/go-bindata
cd $GOPATH/src/hwcloudcli/
chmod 777 ./go-bindata
./go-bindata -o metaRepo/metaRepo.go -pkg metaRepo metaFile/...

echo "building project windows ..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version}" -o hcloud.exe
zip ${Package_NAME}-windows-${Release_Version}-amd64.zip hcloud.exe
rm -f ./hcloud.exe

echo "building project mac ..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version}" -o hcloud
tar zcvf ${Package_NAME}-mac-${Release_Version}-amd64.tgz hcloud
rm -f ./hcloud

echo "building project linux ..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version}" -o hcloud
tar zcvf ${Package_NAME}-linux-${Release_Version}-amd64.tgz hcloud
rm -f ./hcloud

echo "building project arm ..."
rm -rf hcloud.syso
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build  -ldflags "-X hwcloudcli/config.version=${Release_Version}" -o hcloud
tar zcvf ${Package_NAME}-linux-${Release_Version}-arm.tgz hcloud
rm -f ./hcloud
rm -f ./go-bindata
echo "build project successful"
##从GOPATH/bin（GOPATH/pkg)拷贝出生成的构建结果，上传软件包使用


