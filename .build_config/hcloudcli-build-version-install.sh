Release_Version="${Release_Version}"
packageNamePrefix=''
cliShortName=''
cliToolName=''
installFileName=''

if [ -z "${Release_Version}" ]; then
  echo "WARNING: Release_Version parameter is not set, use default '0.0.0'"
  Release_Version=0.0.0
fi

echo "${Release_Version}" >> version.txt

packageNamePrefix="huaweicloud"
cliShortName="huaweicloud-cli"
cliToolName="hcloud"
installFileName="hcloud_install.sh"

escapedDepository=$(echo "${Depository}" | sed 's/\//\\\//g')
sed -i "s/{GITHUB_REPO}/${escapedDepository}/g" ./install.sh
sed -i "s/{PACKAGE_NAME}/${packageNamePrefix}/g" ./install.sh
sed -i "s/{SHORT_CLI_NAME}/${cliShortName}/g" ./install.sh
sed -i "s/{CLI_TOOL_NAME}/${cliToolName}/g" ./install.sh
if [ "${Environment}" = "beta" ]; then
  sed -i "s/64\.tar/64-beta.tar/g" ./install.sh
  sed -i "s/curl -L/curl --insecure -L/g" ./install.sh
elif [ "${Environment}" = "gamma" ]; then
  sed -i "s/64\.tar/64-gamma.tar/g" ./install.sh
  sed -i "s/curl -L/curl --insecure -L/g" ./install.sh
fi

mv install.sh "${installFileName}"
