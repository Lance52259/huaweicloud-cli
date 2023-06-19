Release_Version=${Release_Version} # 自定义构建包版本号
CID_BUILD_TIME=${CID_BUILD_TIME}
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
packageNamePrefix=''
cliShortName=''
cliToolName=''
installFileName=''

echo "Building version.txt..."
echo "${Release_Version}" >> version.txt

if [ ${Station} == "g42" ]; then
  packageNamePrefix="g42cloud"
  cliShortName="G42Cloud CLI"
  cliToolName="g42"
  installFileName="g42_install.sh"
elif [ ${Station} == "ecloud" ]; then
  packageNamePrefix="ecloud"
  cliShortName="ECLI"
  cliToolName="ecloud"
  installFileName="ecloud_install.sh"
elif [ ${Station} == "cae" ]; then
  packageNamePrefix="caecloud"
  cliShortName="CaeCLI"
  cliToolName="cae"
  installFileName="cae_install.sh"
elif [ ${Station} == "fe" ]; then
  packageNamePrefix="fecloud"
  cliShortName="FE CLI"
  cliToolName="fe"
  installFileName="fe_install.sh"
elif [ ${Station} == "cloud" ]; then
  packageNamePrefix="cloud"
  cliShortName="Cloud CLI"
  cliToolName="cloud"
  installFileName="cloud_install.sh"
else
  packageNamePrefix="huaweicloud"
  cliShortName="KooCLI"
  cliToolName="hcloud"
  installFileName="hcloud_install.sh"
fi

sed -i "s/DEPOSITORY/$(echo ${Depository//\//\\\/})/g" ./install.sh
sed -i "s/CLI_PACKAGE_NAME_PREFIX/${packageNamePrefix}/g" ./install.sh
sed -i "s/SHORT_CLI_NAME/${cliShortName}/g" ./install.sh
sed -i "s/CLI_TOOL_NAME/${cliToolName}/g" ./install.sh
if [ ${Environment} == "beta" ]; then
  sed -i "s/64.tar/64-beta.tar/g" ./install.sh
  sed -i "s/curl/curl --insecure/g" ./install.sh
elif [ ${Environment} == "gamma" ]; then
  sed -i "s/64.tar/64-gamma.tar/g" ./install.sh
  sed -i "s/curl/curl --insecure/g" ./install.sh
fi

mv install.sh ${installFileName}

find ${Package_NAME}* version* ${installFileName} > tmp.list
tar -T tmp.list -zcvf ${Package_NAME}-${CID_BUILD_TIME}.tar.gz
rm -rf tmp.list version.txt  ${Package_NAME}-windows* ${Package_NAME}-mac* ${Package_NAME}-linux*
echo "Project built."