Release_Version=${Release_Version} # 自定义构建包版本号
Depository=${Depository}
envType=${envType}
CID_BUILD_TIME=${CID_BUILD_TIME}
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。

echo "building version.txt ..."
echo "${Release_Version}" >> version.txt

sed -i "s/DEPOSITORY/$(echo ${Depository//\//\\\/})/g" ./hcloud_install.sh
if [ ${envType} == beta ]
then
	sed -i "s/64.tar/64-beta.tar/g" ./hcloud_install.sh
	sed -i "s/curl/curl --insecure/g" ./hcloud_install.sh
fi

find ${Package_NAME}* version* hcloud_install.sh > tmp.list
tar -T tmp.list -zcvf ${Package_NAME}-${CID_BUILD_TIME}.tar.gz
rm -rf tmp.list version.txt  ${Package_NAME}-windows* ${Package_NAME}-mac* ${Package_NAME}-linux*
echo "build project successful"
