WORK_SPACE=$(cd $(dirname $0)/..; pwd)
go version

if [ -z "${Station}" ]; then
  echo "ERROR: Station parameter is not set"
  exit 1
fi

if [ -z "${Release_Version}" ]; then
  echo "ERROR: Release_Version parameter is not set"
  exit 1
fi

if [ -z "${Package_NAME}" ]; then
  echo "ERROR: Package_NAME parameter is not set"
  exit 1
fi

flags="-X hwcloudcli/util.CliVersion=${Release_Version} -X hwcloudcli/system.DepositoryUrl=${Depository}
-X hwcloudcli/resource.ApiExplorerDomain=${Api_Url} -X hwcloudcli/util.Environment=${Environment}
-X hwcloudcli/util.Station=${Station} -X hwcloudcli/system.codelabsDomain=${codelabsDomain}
-X hwcloudcli/system.codelabsTemplateDetailUrl=${CodelabsTemplateDetailUrl}
-X hwcloudcli/cli.ecsAgencyAKSKUrl=${ecsAgencyAKSKUrl} -X hwcloudcli/util.SupportBaseUrl=${SupportBaseUrl}
-X hwcloudcli/cli.consoleUrl=${consoleUrl}
-X hwcloudcli/util.PrivacyStatementUrl=${privacyStatementUrl} -X hwcloudcli/cli.defaultIamHost=${defaultIamHost}
-X hwcloudcli/sso.identityCenterUrl=${identityCenterUrl} -X hwcloudcli/sso.identityCenterPortalUrl=${identityCenterPortalUrl}
-X hwcloudcli/config.stationEndpoint=${stationEndpoint}"

if [ -z "${Go_Proxy}" ]; then
  echo "ERROR: Go_Proxy parameter is not set"
  exit 1
fi
export GOPROXY="${Go_Proxy}"
export GONOSUMDB=*
export GOSUMDB=off
export GOMODCACHE=/home/admin/go_workspace

if [ "${Station}" = "intl" ] || [ "${Station}" = "europe" ]; then
  mv README-EN.md README.md
elif [ "${Station}" = "g42" ]; then
  mv README-G42.md README.md
elif [ "${Station}" = "ecloud" ]; then
  mv README-ECLOUD.md README.md
elif [ "${Station}" = "cae" ]; then
  mv README-CAE.md README.md
elif [ "${Station}" = "fe" ]; then
  mv README-FE.md README.md
elif [ "${Station}" = "cloud" ]; then
  mv README-CLOUD.md README.md
elif [ "${Station}" = "pcloud" ]; then
  mv README-PCLOUD.md README.md
else
  mv README-CN.md README.md
fi

if [ "${Station}" = "cn" ] || [ "${Station}" = "intl" ] || [ "${Station}" = "europe" ]; then
  cliName="hcloud"
else
  cliName="${Station}"
fi

cli_env_suffix=""
if [ "${Environment}" = "beta" ] || [ "${Environment}" = "gamma" ]; then
  cli_env_suffix="-${Environment}"
fi

echo "Building hcloud.syso..."
go install github.com/akavel/rsrc@v0.10.2 || { echo "WARNING: go install rsrc failed, building without Windows icon"; }
RSRC_BIN=$(go env GOPATH)/bin/rsrc
if [ ! -f "${RSRC_BIN}" ]; then
  RSRC_BIN=$(which rsrc 2>/dev/null || echo "")
fi
if [ -n "${RSRC_BIN}" ] && [ -f "${RSRC_BIN}" ]; then
  sed -i "s/PUBLIC_KEY_TOKEN/${publicKey}/g" "${WORK_SPACE}/cmd/hcloud/ico.manifest"
  "${RSRC_BIN}" -manifest "${WORK_SPACE}/cmd/hcloud/ico.manifest" -o "${WORK_SPACE}/cmd/hcloud/hcloud.syso" -ico "${WORK_SPACE}/cmd/hcloud/hcloud.ico" || echo "WARNING: rsrc failed, building without icon"
fi
rm -rf "${WORK_SPACE}/cmd/hcloud/hcloud.ico"
rm -rf "${WORK_SPACE}/cmd/hcloud/ico.manifest"

echo "Building project for Windows..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-s -bindnow ${flags}" -o "../../${cliName}.exe" 2>&1 || { echo "ERROR: go build windows/amd64 failed"; exit 1; }
cd ../../
zip "${Package_NAME}-windows-amd64${cli_env_suffix}.zip" "${cliName}.exe" README.md OpenSourceSoftwareNotice.md
rm -rf "./${cliName}.exe" ./cmd/hcloud/hcloud.syso

echo "Building project for macOS AMD..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=darwin GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-s -bindnow ${flags}" -o "../../${cliName}" 2>&1 || { echo "ERROR: go build darwin/amd64 failed"; exit 1; }
cd ../../
tar zcvf "${Package_NAME}-mac-amd64${cli_env_suffix}.tar.gz" "${cliName}" README.md OpenSourceSoftwareNotice.md
rm -f "./${cliName}"

echo "Building project for Linux AMD..."
cd ./cmd/hcloud
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 CGO_CFLAGS="-D_FORTIFY_SOURCE=2 -O2 -ftrapv" go build -buildmode=pie -ldflags "-s -bindnow ${flags}" -o "../../${cliName}" 2>&1 || { echo "ERROR: go build linux/amd64 failed"; exit 1; }
cd ../../
tar zcvf "${Package_NAME}-linux-amd64${cli_env_suffix}.tar.gz" "${cliName}" README.md OpenSourceSoftwareNotice.md
rm -f "./${cliName}"
