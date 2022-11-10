WORK_SPACE=$(cd $(dirname $0)/..; pwd)
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
Release_Version=${Release_Version} # 自定义构建包版本号
Depository=${Depository}
Environment=${Environment}
goProxy=${goProxy}
flags="-X hwcloudcli/util.CliVersion=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository} -X hwcloudcli/model.OriginRepoUrl=${originRepoUrl} -X hwcloudcli/config.ApiExplorerDomain=${Api_Url} -X hwcloudcli/util.Environment=${Environment} -X hwcloudcli/system.devStarDomain=${devStarDomain} -X hwcloudcli/system.codelabsListCodeSamples=${codelabsListCodeSamples} -X hwcloudcli/system.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl} -X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/util.SupportBaseUrl=${SupportBaseUrl} -X hwcloudcli/util.errorCenterBaseUrl=${errorCenterBaseUrl} -X hwcloudcli/cli.privacyStatementUrl=${privacyStatementUrl} -X hwcloudcli/cli.defaultIamHost=${defaultIamHost}"

export GOPROXY=${goProxy}
export GONOSUMDB=*

echo "Building hcloud.syso..."
go get github.com/akavel/rsrc@v0.8.0
sed -i "s/PUBLIC_KEY_TOKEN/${publicKey}/g" ${WORK_SPACE}/cmd/hcloud/ico.manifest
/root/go/bin/rsrc -manifest ${WORK_SPACE}/cmd/hcloud/ico.manifest -o ${WORK_SPACE}/cmd/hcloud/hcloud.syso -ico ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/ico.manifest

if [ ${Environment} == "intl" ]; then
  mv README-EN.md README.md
elif [ ${Environment} == "g42" ]; then
  mv README-G42.md README.md
elif [ ${Environment} == "ecloud" ]; then
  mv README-ECLOUD.md README.md
else
  mv README-CN.md README.md
fi

cliName="hcloud"
if [ ${Environment} == "g42" ]; then
  cliName="g42"
elif [ ${Environment} == "ecloud" ]; then
  cliName="ecloud"
fi

// obsutil 修改了依赖包
go mod tidy
echo "var UnsafeDefaultTemplateFuncs = defaultTemplateFuncs" >>${cheggaaa_package_dir}/template.go


echo "Building project for Windows..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}.exe

cd ../../
if [ ${Environment} == "beta" ]; then
  zip ${Package_NAME}-windows-amd64-beta.zip ${cliName}.exe README.md OpenSourceSoftwareNotice.md
  sha256sum ${Package_NAME}-windows-amd64-beta.zip >${Package_NAME}-windows-amd64-beta.zip.sha256
else
  zip ${Package_NAME}-windows-amd64.zip ${cliName}.exe README.md OpenSourceSoftwareNotice.md
  sha256sum ${Package_NAME}-windows-amd64.zip >${Package_NAME}-windows-amd64.zip.sha256
fi
rm -rf ./${cliName}.exe ./cmd/hcloud/hcloud.syso

echo "Building project for macOS AMD..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}
strip ../../${cliName}
cd ../../
if [ ${Environment} == "beta" ]; then
  tar zcvf ${Package_NAME}-mac-amd64-beta.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
  sha256sum ${Package_NAME}-mac-amd64-beta.tar.gz >${Package_NAME}-mac-amd64-beta.tar.gz.sha256
else
  tar zcvf ${Package_NAME}-mac-amd64.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
  sha256sum ${Package_NAME}-mac-amd64.tar.gz >${Package_NAME}-mac-amd64.tar.gz.sha256
fi
rm -f ./${cliName}

echo "Building project for Linux AMD..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-linkmode=external -extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}
strip ../../${cliName}
cd ../../
if [ ${Environment} == "beta" ]; then
  tar zcvf ${Package_NAME}-linux-amd64-beta.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
  sha256sum ${Package_NAME}-linux-amd64-beta.tar.gz >${Package_NAME}-linux-amd64-beta.tar.gz.sha256
else
  tar zcvf ${Package_NAME}-linux-amd64.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
  sha256sum ${Package_NAME}-linux-amd64.tar.gz >${Package_NAME}-linux-amd64.tar.gz.sha256
fi
rm -f ./${cliName}
