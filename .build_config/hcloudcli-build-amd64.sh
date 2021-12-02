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
goProxy=${goProxy}
flags="-X hwcloudcli/config.version=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository} -X hwcloudcli/config.ApiExplorerDomain=${Api_Url} -X hwcloudcli/config.ApiExplorerBackup=${Api_Url_BackUp} -X hwcloudcli/meta.EnvType=${envType} -X hwcloudcli/config.DevStarDomain=${DevStarDomain} -X hwcloudcli/config.DevStarTemplateDomain=${DevStarTemplateDomain} -X hwcloudcli/cli.ReportInfoFlag=${Report_Info_Flag} -X hwcloudcli/cli.codelabsDomain=${CodelabsDomain} -X hwcloudcli/cli.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl} -X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/config.SupportBaseUrl=${SupportBaseUrl} -X hwcloudcli/util.errorCenterBaseUrl=${errorCenterBaseUrl} -X hwcloudcli/cli.internationalFlag=${International_Flag}"

export GOPROXY=${goProxy}
export GONOSUMDB=*

echo "building hcloud.syso ..."
go get github.com/akavel/rsrc@v0.8.0
sed -i "s/PUBLIC_KEY_TOKEN/${publicKeyToken}/g" ${WORK_SPACE}/cmd/hcloud/ico.manifest
/root/go/bin/rsrc -manifest ${WORK_SPACE}/cmd/hcloud/ico.manifest -o ${WORK_SPACE}/cmd/hcloud/hcloud.syso -ico ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/ico.manifest

if [ ${International_Flag} == "true" ]
then
  mv README-EN.md README.md
else
  mv README-CN.md README.md
fi

echo "building project windows ..."
cd ./cmd/hcloud
if [ ${Report_Info_Flag} == "true" ]
then
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -tags "!unReport" -o ../../hcloud.exe
else
  CGO_ENABLED=0 GOOS=windows GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -tags "unReport" -o ../../hcloud.exe
fi
cd ../../
if [ ${envType} == "beta" ]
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
if [ ${Report_Info_Flag} == "true" ]
then
  CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -tags "!unReport" -o ../../hcloud
else
  CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -tags "unReport" -o ../../hcloud
fi
strip ../../hcloud
cd ../../
if [ ${envType} == "beta" ]
then
	tar zcvf ${Package_NAME}-mac-amd64-beta.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-amd64-beta.tar.gz > ${Package_NAME}-mac-amd64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-mac-amd64.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-amd64.tar.gz > ${Package_NAME}-mac-amd64.tar.gz.sha256
fi
rm -f ./hcloud

echo "building project linux amd ..."
cd ./cmd/hcloud
if [ ${Report_Info_Flag} == "true" ]
then
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-linkmode=external -extldflags \"-Wl,-z,now\" ${flags}" -tags "!unReport" -o ../../hcloud
else
 CGO_ENABLED=0 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-linkmode=external -extldflags \"-Wl,-z,now\" ${flags}" -tags "unReport" -o ../../hcloud
fi
strip ../../hcloud
cd ../../
if [ ${envType} == "beta" ]
then
	tar zcvf ${Package_NAME}-linux-amd64-beta.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-amd64-beta.tar.gz > ${Package_NAME}-linux-amd64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-linux-amd64.tar.gz hcloud README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-amd64.tar.gz > ${Package_NAME}-linux-amd64.tar.gz.sha256
fi
rm -f ./hcloud
