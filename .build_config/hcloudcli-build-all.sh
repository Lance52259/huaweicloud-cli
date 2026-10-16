CID_BUILD_TIME="${CID_BUILD_TIME}"
Package_NAME="${Package_NAME}"

if [ -z "${Station}" ]; then
  echo "WARNING: Station parameter is not set, use default 'cn'"
  Station=cn
fi

if [ -z "${Package_NAME}" ]; then
  echo "WARNING: Package_NAME parameter is not set, use default 'huaweicloud-cli'"
  Package_NAME=huaweicloud-cli
fi

find "${Package_NAME}"* version* *_install.sh > tmp.list
tar -T tmp.list -zcvf "${Package_NAME}-${CID_BUILD_TIME}.tar.gz"
rm -rf tmp.list version.txt* *_install.sh "${Package_NAME}-windows"* "${Package_NAME}-mac"* "${Package_NAME}-linux"*
echo "Project built."
