WORK_SPACE=$(cd $(dirname $0)/..; pwd)
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
Release_Version=${Release_Version} # 自定义构建包版本号
export GO111MODULE=off
mkdir -p /tmp/hwcloudcli
cp -rf * /tmp/hwcloudcli/
mkdir -p gopath/src
cp -rf  /tmp/hwcloudcli gopath/src/
export GOPATH=$WORK_SPACE/gopath

cp -rf /tmp/hwcloudcli/golib/* $GOPATH/src
echo "GOROOT======"$GOROOT
echo "WORK_SPACE======"$WORK_SPACE
echo "GOPATH======"$GOPATH
export GOPROXY=http://cmc-cd-mirror.rnd.huawei.com/goproxy/
ls -l $GOPATH/src
cd $GOPATH/src/hwcloudcli/
ls -l
mkdir -p bin
#cd ${WORK_SPACE}/golib/github.com/jteeuwen/go-bindata
#GOOS=linux GOARCH=amd64 go build -o ${WORK_SPACE}/go-bindata
#cd ${WORK_SPACE}
chmod 777 ./go-bindata

ls -l
./go-bindata -o metaRepo/metaRepo.go -pkg metaRepo metaFile/...

echo "building project windows ..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build  -ldflags "-X huawei.com/hcloud/config.version=${Release_Version}" -o ./bin/hcloud.exe
zip ./bin/${Package_NAME}-windows-${Release_Version}-amd64.zip ./bin/hcloud.exe
rm -f ./bin/hcloud.exe

echo "building project mac ..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build  -ldflags "-X huawei.com/hcloud/config.version=${Release_Version}" -o bin/hcloud
tar zcvf bin/${Package_NAME}-mac-${Release_Version}-amd64.tgz -C bin hcloud
rm -f ./bin/hcloud

echo "building project linux ..."
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build  -ldflags "-X huawei.com/hcloud/config.version=${Release_Version}" -o bin/hcloud
tar zcvf bin/${Package_NAME}-linux-${Release_Version}-amd64.tgz -C bin hcloud
rm -f ./bin/hcloud

echo "building project arm ..."
CGO_ENABLED=0 GOOS=linux GOARCH=arm go build  -ldflags "-X huawei.com/hcloud/config.version=${Release_Version}" -o bin/hcloud
tar zcvf bin/${Package_NAME}-linux-${Release_Version}-arm.tgz -C bin hcloud
rm -f ./bin/hcloud

echo "build project successful"
##从GOPATH/bin（GOPATH/pkg)拷贝出生成的构建结果，上传软件包使用


