Release_Version=${Release_Version} # 自定义构建包版本号
Depository=${Depository}
Environment=${Environment}
CID_BUILD_TIME=${CID_BUILD_TIME}
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。

echo "Building version.txt..."
echo "${Release_Version}" >> version.txt

if [ ${Environment} == "g42" ]; then
  packageNamePrefix="g42cloud"
  cliName = "G42Cloud CLI"
  cliShortName="g42"
  installFileName="g42_install.sh"
elif [ ${Environment} == "ecloud" ]; then
  packageNamePrefix="ecloud"
  cliName = "ECLI"
  cliShortName="ecloud"
  installFileName="ecloud_install.sh"
elif [ ${Environment} == "caecloud" ]; then
  packageNamePrefix="caecloud"
  cliName = "CaeCLI"
  cliShortName="cae"
  installFileName="cae_install.sh"
else
  packageNamePrefix="huaweicloud"
  cliName = "KooCLI"
  cliShortName="hcloud"
  installFileName="hcloud_install.sh"
fi

sed -i "s/DEPOSITORY/$(echo ${Depository//\//\\\/})/g" ./install.sh
sed -i "s/CLI_PACKAGE_NAME_PREFIX/${packageNamePrefix}/g" ./install.sh
sed -i "s/CLI_NAME/$(echo ${cliName})/g" ./install.sh
sed -i "s/CLI_SHORT_NAME/${cliShortName}/g" ./install.sh
if [ ${Environment} == "beta" ]; then
	sed -i "s/64.tar/64-beta.tar/g" ./install.sh
	sed -i "s/curl/curl --insecure/g" ./install.sh
fi

mv install.sh ${installFileName}

find ${Package_NAME}* version* ${installFileName} > tmp.list
tar -T tmp.list -zcvf ${Package_NAME}-${CID_BUILD_TIME}.tar.gz
rm -rf tmp.list version.txt  ${Package_NAME}-windows* ${Package_NAME}-mac* ${Package_NAME}-linux*
echo "Project built."