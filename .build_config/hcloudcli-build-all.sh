Release_Version=${Release_Version} # 自定义构建包版本号
Depository=${Depository}
Environment=${Environment}
CID_BUILD_TIME=${CID_BUILD_TIME}
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。

echo "Building version.txt..."
echo "${Release_Version}" >> version.txt

installFileName="hcloud_install.sh"
if [ ${Environment} == "g42" ]; then
  installFileName="g42_install.sh"
elif [ ${Environment} == "ecloud" ]; then
  installFileName="ecloud_install.sh"
fi

sed -i "s/DEPOSITORY/$(echo ${Depository//\//\\\/})/g" ./${installFileName}
if [ ${Environment} == "beta" ]; then
	sed -i "s/64.tar/64-beta.tar/g" ./${installFileName}
	sed -i "s/curl/curl --insecure/g" ./${installFileName}
fi

find ${Package_NAME}* version* ${installFileName} > tmp.list
tar -T tmp.list -zcvf ${Package_NAME}-${CID_BUILD_TIME}.tar.gz
rm -rf tmp.list version.txt  ${Package_NAME}-windows* ${Package_NAME}-mac* ${Package_NAME}-linux*
echo "Project built."