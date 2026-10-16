go version

if [ -z "${Station}" ]; then
  echo "WARNING: Station parameter is not set, use default 'cn'"
  Station=cn
fi

if [ -z "${Release_Version}" ]; then
  echo "WARNING: Release_Version parameter is not set, use default '0.0.0'"
  Release_Version=0.0.0
fi

if [ -z "${Package_NAME}" ]; then
  echo "WARNING: Package_NAME parameter is not set, use default 'huaweicloud-cli'"
  Package_NAME=huaweicloud-cli
fi

flags="-X hwcloudcli/util.CliVersion=${Release_Version} -X hwcloudcli/system.DepositoryUrl=${Depository}
-X hwcloudcli/util.Environment=${Environment}
-X hwcloudcli/util.Station=${Station} -X hwcloudcli/system.codelabsDomain=${codelabsDomain}
-X hwcloudcli/system.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl}
-X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/util.SupportBaseUrl=${SupportBaseUrl}
-X hwcloudcli/cli.consoleUrl=${consoleUrl}
-X hwcloudcli/util.PrivacyStatementUrl=${privacyStatementUrl} -X hwcloudcli/cli.defaultIamHost=${defaultIamHost}
-X hwcloudcli/sso.identityCenterUrl=${identityCenterUrl} -X hwcloudcli/sso.identityCenterPortalUrl=${identityCenterPortalUrl}
-X hwcloudcli/config.stationEndpoint=${stationEndpoint}"

if [ -z "${Go_Proxy}" ]; then
  echo "WARNING: Go_Proxy parameter is not set, keep current GOPROXY"
else
  export GOPROXY="${Go_Proxy}"
fi
export GONOSUMDB=*
export GOSUMDB=off
export GOMODCACHE=/home/admin/go_workspace

if [ "${Station}" = "cn" ] || [ "${Station}" = "intl" ] || [ "${Station}" = "europe" ]; then
  cliName="hcloud"
else
  cliName="${Station}"
fi

cli_env_suffix=""
if [ "${Environment}" = "beta" ] || [ "${Environment}" = "gamma" ]; then
  cli_env_suffix="-${Environment}"
fi

echo "Building project for macOS Arm..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=arm64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-s -bindnow ${flags}" -o "../../${cliName}" 2>&1 || { echo "ERROR: go build darwin/arm64 failed"; exit 1; }
cd ../../
tar zcvf "${Package_NAME}-mac-arm64${cli_env_suffix}.tar.gz" "${cliName}" README.md OpenSourceSoftwareNotice.md
rm -f "./${cliName}"

echo "Building project for Linux Arm..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=arm64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-s -bindnow ${flags}" -o "../../${cliName}" 2>&1 || { echo "ERROR: go build linux/arm64 failed"; exit 1; }
cd ../../
tar zcvf "${Package_NAME}-linux-arm64${cli_env_suffix}.tar.gz" "${cliName}" README.md OpenSourceSoftwareNotice.md
rm -f "./${cliName}"
