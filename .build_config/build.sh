WORK_SPACE=$(cd $(dirname $0)/..; pwd)
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
Release_Version=${Release_Version} # 自定义构建包版本号
Depository=${Depository}
Api_Url=${Api_Url}
Api_Url_BackUp=${Api_Url_BackUp}
envType=${envType}
DevStarDomain=${DevStarDomain}
DevStarTemplateDomain=${DevStarTemplateDomain}
Report_Info_Flag=${Report_Info_Flag}
International_Flag=${International_Flag}
CID_BUILD_TIME=${CID_BUILD_TIME}
flags="-X hwcloudcli/config.version=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository} -X hwcloudcli/config.ApiExplorerDomain=${Api_Url} -X hwcloudcli/config.ApiExplorerBackup=${Api_Url_BackUp} -X hwcloudcli/meta.EnvType=${envType} -X hwcloudcli/config.DevStarDomain=${DevStarDomain} -X hwcloudcli/config.DevStarTemplateDomain=${DevStarTemplateDomain} -X hwcloudcli/config.ReportInfoFlag=${Report_Info_Flag} -X hwcloudcli/config.codelabsDomain=${CodelabsDomain} -X hwcloudcli/config.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl}"
##export GO111MODULE=off
export GOPROXY=http://cmc.centralrepo.rnd.huawei.com/cbu-go,direct
export GONOSUMDB=*

echo "building hcloud.syso ..."
go get github.com/akavel/rsrc@v0.8.0
/root/go/bin/rsrc -manifest ${WORK_SPACE}/cmd/hcloud/ico.manifest -o ${WORK_SPACE}/cmd/hcloud/hcloud.syso -ico ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/ico.manifest

if [ ${International_Flag} == true ]
then
  mv README-EN.md README.md
else
  mv README-CN.md README.md
fi

echo "building version.txt ..."
echo "${Release_Version}" >> version.txt

echo "building project windows ..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build  -ldflags "${flags}" -o ../../hcloud.exe
cd ../../
if [ ${envType} == beta ]
then
	zip ${Package_NAME}-windows-amd64-beta.zip hcloud.exe README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-windows-amd64-beta.zip > ${Package_NAME}-windows-amd64-beta.zip.sha256
else
	zip ${Package_NAME}-windows-amd64.zip hcloud.exe README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-windows-amd64.zip > ${Package_NAME}-windows-amd64.zip.sha256
fi
rm -f ./hcloud.exe

echo "building project mac amd ..."
cd ./cmd/hcloud
rm -rf hcloud.syso
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 go build  -ldflags "${flags}" -o ../../hcloud
cd ../../
if [ ${envType} == beta ]
then
	tar zcvf ${Package_NAME}-mac-amd64-beta.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-amd64-beta.tar.gz > ${Package_NAME}-mac-amd64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-mac-amd64.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-amd64.tar.gz > ${Package_NAME}-mac-amd64.tar.gz.sha256
fi
rm -f ./hcloud

echo "building project mac arm ..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 go build  -ldflags "${flags}" -o ../../hcloud
cd ../../
if [ ${envType} == beta ]
then
	tar zcvf ${Package_NAME}-mac-arm64-beta.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-arm64-beta.tar.gz > ${Package_NAME}-mac-arm64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-mac-arm64.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-arm64.tar.gz > ${Package_NAME}-mac-arm64.tar.gz.sha256
fi
rm -f ./hcloud

echo "building project linux amd ..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build  -ldflags "${flags}" -o ../../hcloud
cd ../../
if [ ${envType} == beta ]
then
	tar zcvf ${Package_NAME}-linux-amd64-beta.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-amd64-beta.tar.gz > ${Package_NAME}-linux-amd64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-linux-amd64.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-amd64.tar.gz > ${Package_NAME}-linux-amd64.tar.gz.sha256
fi
rm -f ./hcloud

echo "building project linux arm ..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build  -ldflags "${flags}" -o ../../hcloud
cd ../../
if [ ${envType} == beta ]
then
	tar zcvf ${Package_NAME}-linux-arm64-beta.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-arm64-beta.tar.gz > ${Package_NAME}-linux-arm64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-linux-arm64.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-arm64.tar.gz > ${Package_NAME}-linux-arm64.tar.gz.sha256
fi
rm -f ./hcloud

sed -i "s/DEPOSITORY/$(echo ${Depository//\//\\\/})/g" ./hcloud_install.sh
if [ ${envType} == beta ]
then
	sed -i "s/64.tar/64-beta.tar/g" ./hcloud_install.sh
	sed -i "s/curl/curl --insecure/g" ./hcloud_install.sh
fi
find ${Package_NAME}* version* hcloud_install.sh > tmp.list
tar -T tmp.list -zcvf ${Package_NAME}-${CID_BUILD_TIME}.tar.gz
rm -rf tmp.list version.txt  ${Package_NAME}-windows* ${Package_NAME}-mac* ${Package_NAME}-linux*
echo "build project successful"
##从GOPATH/bin（GOPATH/pkg)拷贝出生成的构建结果，上传软件包使用