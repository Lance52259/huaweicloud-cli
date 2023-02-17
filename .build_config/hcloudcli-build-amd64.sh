WORK_SPACE=$(cd $(dirname $0)/..; pwd)
flags="-X hwcloudcli/util.CliVersion=${Release_Version} -X hwcloudcli/system.DepositoryUrl=${Depository} -X hwcloudcli/cli.apiExplorerDomain=${Api_Url} -X hwcloudcli/util.Environment=${Environment} -X hwcloudcli/util.Station=${Station} -X hwcloudcli/system.devStarDomain=${devStarDomain} -X hwcloudcli/system.codelabsListCodeSamples=${codelabsListCodeSamples} -X hwcloudcli/system.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl} -X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/util.SupportBaseUrl=${SupportBaseUrl} -X hwcloudcli/cli.errorCenterNoteUrl=${errorCenterBaseUrl} -X hwcloudcli/util.PrivacyStatementUrl=${privacyStatementUrl} -X hwcloudcli/cli.defaultIamHost=${defaultIamHost}"

export GOPROXY=${goProxy}
export GONOSUMDB=*

echo "Building hcloud.syso..."
go get github.com/akavel/rsrc@v0.8.0
sed -i "s/PUBLIC_KEY_TOKEN/${publicKey}/g" ${WORK_SPACE}/cmd/hcloud/ico.manifest
/root/go/bin/rsrc -manifest ${WORK_SPACE}/cmd/hcloud/ico.manifest -o ${WORK_SPACE}/cmd/hcloud/hcloud.syso -ico ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/hcloud.ico
rm -rf ${WORK_SPACE}/cmd/hcloud/ico.manifest

if [ ${Station} == "intl" ] || [ ${Station} == "europe" ]; then
  mv README-EN.md README.md
elif [ ${Station} == "g42" ]; then
  mv README-G42.md README.md
elif [ ${Station} == "ecloud" ]; then
  mv README-ECLOUD.md README.md
elif [ ${Station} == "cae" ]; then
  mv README-CAE.md README.md
else
  mv README-CN.md README.md
fi

if [ ${Station} == "cn" ] || [ ${Station} == "intl" ] ||  [ ${Station} == "europe" ] ; then
  cliName="hcloud"
else
  cliName=${Station}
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
elif [ ${Environment} == "gamma" ]; then
  zip ${Package_NAME}-windows-amd64-gamma.zip ${cliName}.exe README.md OpenSourceSoftwareNotice.md
else
  zip ${Package_NAME}-windows-amd64.zip ${cliName}.exe README.md OpenSourceSoftwareNotice.md
fi
rm -rf ./${cliName}.exe ./cmd/hcloud/hcloud.syso

echo "Building project for macOS AMD..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}
strip ../../${cliName}
cd ../../
if [ ${Environment} == "beta" ]; then
  tar zcvf ${Package_NAME}-mac-amd64-beta.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
elif [ ${Environment} == "gamma" ]; then
  tar zcvf ${Package_NAME}-mac-amd64-gamma.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
else
  tar zcvf ${Package_NAME}-mac-amd64.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
fi
rm -f ./${cliName}

echo "Building project for Linux AMD..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-linkmode=external -extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}
strip ../../${cliName}
cd ../../
if [ ${Environment} == "beta" ]; then
  tar zcvf ${Package_NAME}-linux-amd64-beta.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
elif [ ${Environment} == "gamma" ]; then
  tar zcvf ${Package_NAME}-linux-amd64-gamma.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
else
  tar zcvf ${Package_NAME}-linux-amd64.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
fi
rm -f ./${cliName}
