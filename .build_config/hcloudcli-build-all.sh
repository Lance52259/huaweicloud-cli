CID_BUILD_TIME="${CID_BUILD_TIME}"
Package_NAME="${Package_NAME}"
installFileName=''

if [ -z "${Station}" ]; then
  echo "ERROR: Station parameter is not set"
  exit 1
fi

if [ -z "${Package_NAME}" ]; then
  echo "ERROR: Package_NAME parameter is not set"
  exit 1
fi

if [ "${Station}" = "g42" ]; then
  installFileName="g42_install.sh"
elif [ "${Station}" = "ecloud" ]; then
  installFileName="ecloud_install.sh"
elif [ "${Station}" = "cae" ]; then
  installFileName="cae_install.sh"
elif [ "${Station}" = "fe" ]; then
  installFileName="fe_install.sh"
elif [ "${Station}" = "cloud" ]; then
  installFileName="cloud_install.sh"
elif [ "${Station}" = "pcloud" ]; then
  installFileName="pcloud_install.sh"
else
  installFileName="hcloud_install.sh"
fi
find "${Package_NAME}"* version* "${installFileName}"* > tmp.list
tar -T tmp.list -zcvf "${Package_NAME}-${CID_BUILD_TIME}.tar.gz"
rm -rf tmp.list version.txt* "${installFileName}"* "${Package_NAME}-windows"* "${Package_NAME}-mac"* "${Package_NAME}-linux"*
echo "Project built."
