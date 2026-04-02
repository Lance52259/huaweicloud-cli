flags="-X hwcloudcli/util.CliVersion=${Release_Version} -X hwcloudcli/system.DepositoryUrl=${Depository}
-X hwcloudcli/resource.ApiExplorerDomain=${Api_Url} -X hwcloudcli/util.Environment=${Environment}
-X hwcloudcli/util.Station=${Station} -X hwcloudcli/system.codelabsDomain=${codelabsDomain}
-X hwcloudcli/system.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl}
-X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/util.SupportBaseUrl=${SupportBaseUrl}
-X hwcloudcli/cli.consoleUrl=${consoleUrl}
-X hwcloudcli/util.PrivacyStatementUrl=${privacyStatementUrl} -X hwcloudcli/cli.defaultIamHost=${defaultIamHost}
-X hwcloudcli/sso.identityCenterUrl=${identityCenterUrl} -X hwcloudcli/sso.identityCenterPortalUrl=${identityCenterPortalUrl}
-X hwcloudcli/config.stationEndpoint=${stationEndpoint} -X hwcloudcli/cli.obsShareConsole=${obsShareConsole}
-X hwcloudcli/cli.obsAesShareKeyPrefix=${obsAesShareKeyPrefix} -X hwcloudcli/cli.obsAesShareIv=${obsAesShareIv}"

export GOPROXY=${Go_Proxy}
export GONOSUMDB=*
export GOMODCACHE=/home/admin/go_workspace

if [ ${Station} == "intl" ]; then
  mv README-EN.md README.md
elif [ ${Station} == "g42" ]; then
  mv README-G42.md README.md
elif [ ${Station} == "ecloud" ]; then
  mv README-ECLOUD.md README.md
elif [ ${Station} == "cae" ]; then
  mv README-CAE.md README.md
elif [ ${Station} == "fe" ]; then
  mv README-FE.md README.md
elif [ ${Station} == "cloud" ]; then
  mv README-CLOUD.md README.md
elif [ ${Station} == "pcloud" ]; then
  mv README-PCLOUD.md README.md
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
chmod -R 755 /home/admin
echo "var UnsafeDefaultTemplateFuncs = defaultTemplateFuncs" >>${cheggaaa_package_dir}/template.go

cli_env_suffix=""
if [ ${Environment} == "beta" ] ||  [ ${Environment} == "gamma" ]; then
  cli_env_suffix=-${Environment}
fi

echo "Building project for macOS Arm..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}
strip ../../${cliName}
cd ../../
tar zcvf ${Package_NAME}-mac-arm64${cli_env_suffix}.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
rm -f ./${cliName}

echo "Building project for Linux Arm..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-linkmode=external -extldflags \"-Wl,-z,now\" ${flags}" -o ../../${cliName}
strip ../../${cliName}
cd ../../
tar zcvf ${Package_NAME}-linux-arm64${cli_env_suffix}.tar.gz ${cliName} README.md OpenSourceSoftwareNotice.md
rm -f ./${cliName}
