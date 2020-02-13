WORK_SPACE=$(cd $(dirname $0)/..; pwd)
SERVICE_NAME=${SERVICE_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
SERVICE_VERSION=${SERVICE_VERSION} # 自定义构建包版本号

export GO111MODULE=off
echo ${GO_PATH}
echo ${GOPATH}
mkdir -p $GOPATH/src
cp -rf golib/* $GOPATH/src
export GOPROXY=http://cmc-cd-mirror.rnd.huawei.com/goproxy/
ls -l
echo ${WORK_SPACE}
mkdir -p bin
#cd ${WORK_SPACE}/golib/github.com/jteeuwen/go-bindata
#GOOS=linux GOARCH=amd64 go build -o ${WORK_SPACE}/go-bindata
#cd ${WORK_SPACE}
chmod 777 ./go-bindata


ls -l
./go-bindata -o metaRepo/metaRepo.go -pkg metaRepo metaFile/...

echo "building project windows ..."
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build  -ldflags "-X huawei.com/hcloud/config.version=${SERVICE_VERSION}" -o ./bin/hcloud.exe
zip ./bin/huaweicloud-cli-windows-${SERVICE_VERSION}-amd64.zip ./bin/hcloud.exe
rm -f ./bin/hcloud.exe

echo "building project mac ..."
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build  -ldflags "-X huawei.com/hcloud/config.version=${SERVICE_VERSION}" -o bin/hcloud
tar zcvf bin/huaweicloud-cli-mac-${SERVICE_VERSION}-amd64.tgz -C bin hcloud
rm -f ./bin/hcloud

if [ $? -ne 0 ];then
exit 1
fi

# 版本号的version相应具有唯一性。
# version为用户可以自己定义的版本号，可在伏羲流水线构建中，通过设置参数的方法传入或者其他方式生成
# $CID_BUILD_TIME和$CID_BUILD_NUMBER是伏羲流水线构建是产生的变量，用于确保version值得唯一性

if [ $image_version ];then
    imageversion=$image_version.$CID_BUILD_TIME.$CID_BUILD_NUMBER
else
    export image_version=1
    imageversion=$image_version.$CID_BUILD_TIME.$CID_BUILD_NUMBER
fi
if [ $name_version ];then
    nameversion=$name_version
else
    nameversion=1.2.3
fi



