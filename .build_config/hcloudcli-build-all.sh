CID_BUILD_TIME=${CID_BUILD_TIME}
Package_NAME=${Package_NAME} # 自定义服务名称供构建打包使用，此处均为小写。
installFileName=''

if [ ${Station} == "g42" ]; then
  installFileName="g42_install.sh"
elif [ ${Station} == "ecloud" ]; then
  installFileName="ecloud_install.sh"
elif [ ${Station} == "cae" ]; then
  installFileName="cae_install.sh"
elif [ ${Station} == "fe" ]; then
  installFileName="fe_install.sh"
elif [ ${Station} == "cloud" ]; then
  installFileName="cloud_install.sh"
else
  installFileName="hcloud_install.sh"
fi
echo "WORKSPACE file."
ls ${WORKSPACE}
echo "WORKSPACE output file."
ls ${WORKSPACE}/output
find ${Package_NAME}* version* ${installFileName}* > tmp.list
tar -T tmp.list -zcvf ${Package_NAME}-${CID_BUILD_TIME}.tar.gz
rm -rf tmp.list version.txt* ${installFileName}* ${Package_NAME}-windows* ${Package_NAME}-mac* ${Package_NAME}-linux*
echo "Project built."