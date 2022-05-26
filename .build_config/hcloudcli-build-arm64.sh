Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
Release_Version=${Release_Version} # 自定义构建包版本号
Depository=${Depository}
Environment=${Environment}
DevStarDomain=${DevStarDomain}
DevStarTemplateDomain=${DevStarTemplateDomain}
goProxy=${goProxy}
flags="-X hwcloudcli/util.CliVersion=${Release_Version} -X hwcloudcli/config.DepositoryUrl=${Depository} -X hwcloudcli/cli.originRepoUrl=${originRepoUrl} -X hwcloudcli/config.ApiExplorerDomain=${Api_Url} -X hwcloudcli/config.ApiExplorerBackup=${Api_Url_BackUp} -X hwcloudcli/meta.Environment=${Environment} -X hwcloudcli/config.DevStarDomain=${DevStarDomain} -X hwcloudcli/config.DevStarTemplateDomain=${DevStarTemplateDomain} -X hwcloudcli/cli.codelabsDomain=${CodelabsDomain} -X hwcloudcli/cli.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl} -X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/config.SupportBaseUrl=${SupportBaseUrl} -X hwcloudcli/util.errorCenterBaseUrl=${errorCenterBaseUrl} -X hwcloudcli/cli.baseDomain=${baseDomain}"

export GOPROXY=${goProxy}
export GONOSUMDB=*

if [ ${Environment} == "ap-southeast-3_intl-prod" ];then
  mv README-EN.md README.md
elif [ ${Environment} == "cn-cmcc1_g42-gamma" ]; then
  mv README-G42.md README.md
else
  mv README-CN.md README.md
fi

cliName="hcloud"
if [ ${Environment} == "cn-cmcc1_g42-gamma" ];then
  cliName="g42"
fi

echo "Building project for macOS Arm..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -o  ../../${cliName}
strip ../../${cliName}
cd ../../
if [ ${Environment} == "cn-north-6_ch-beta" ];then
	tar zcvf ${Package_NAME}-mac-arm64-beta.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-arm64-beta.tar.gz > ${Package_NAME}-mac-arm64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-mac-arm64.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-mac-arm64.tar.gz > ${Package_NAME}-mac-arm64.tar.gz.sha256
fi
rm -f ./${cliName}

echo "Building project for Linux Arm..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-linkmode=external -extldflags \"-Wl,-z,now\" ${flags}" -o  ../../${cliName}
strip ../../${cliName}
cd ../../
if [ ${Environment} == "cn-north-6_ch-beta" ];then
	tar zcvf ${Package_NAME}-linux-arm64-beta.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-arm64-beta.tar.gz > ${Package_NAME}-linux-arm64-beta.tar.gz.sha256
else
	tar zcvf ${Package_NAME}-linux-arm64.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
	sha256sum ${Package_NAME}-linux-arm64.tar.gz > ${Package_NAME}-linux-arm64.tar.gz.sha256
fi
rm -f ./hcloud