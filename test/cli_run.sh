#!/bin/bash

#配置元数据路径，一般为C:\Users\工号\.hcloud\metaRepo
metadata_path=""

#AK、SK、project_id、region需要每个人单独配置
AK=""
SK=""
project_id=""
region=""


current_path=$(cd `dirname $0`; pwd)
echo $curent_path
project_path=$current_path"/hcloud.exe"


doGenerateCmd()
{
	sh generate.sh $project_path
	if [ "$?" -ne "0" ]; then
	  echo "doGenerateCmd failed"
	  exit 1
	fi
}

doHelpCmd()
{
	sh help.sh $project_path $metadata_path
	if [ "$?" -ne "0" ]; then
	  echo "doHelpCmd failed"
	  exit 1
	fi
}

doConfigureCmd()
{
	sh configure.sh $project_path $AK $SK $project_id $region
	if [ "$?" -ne "0" ]; then
	  echo "doConfigureCmd failed"
	  exit 1
	fi
}

doEcsCommand()
{
	sh ecs.sh $project_path $region
	if [ "$?" -ne "0" ]; then
		echo "doEcsCommand failed"
		exit 1
	fi 
}

case "$1" in
    generate)
	    doGenerateCmd
		;;
		
    cmdHelp)
	    doHelpCmd
		;;
		
	configure)
	     doConfigureCmd
		 ;;
		 
	all)
		doGenerateCmd
	    #doHelpCmd
		doConfigureCmd
		doEcsCommand
		;;
		
	*)
		echo " generate: do generate command"
		echo "  cmdhelp: do help command"
		echo "configure: do configure command"
		echo "      all: do generate command, help command, configure command and service command"
		exit 1
		;;
	
esac

exit 0