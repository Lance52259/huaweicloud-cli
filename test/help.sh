#!/bin/bash
#help命令的用例
project_path=$1
num=0
metadata_path=$2
custom_path=$metadata_path"\custom"
template_path=$metadata_path"\template"



#获取元数据模板目录下的文件夹
cd $metadata_path
for tmp_dir in $(ls $metadata_path)
do
	if [ -d $tmp_dir ]; then
		cd $tmp_dir
		for dir in $(ls $template_path)
		do 
			if [ -d $dir ]; then
				cd $dir
				for file in $(ls *)
				do
					num=`expr $num + 1` 
					len=${#file}
					api=${file:0:len-5}
					cmd=" $dir $api --help"
					output=`$project_path$cmd`
					echo $output
					result=$(echo $output | grep "Description")
					if [[ ! -n "$output" ]] || [[ ! -n "$result" ]]; then
					  echo $cmd "failed"
					  exit 1
					fi  
					echo -e "case"$num $cmd "finish\n"
				done
				cd ../
			fi
		done
		cd ../
	fi
done

#用例执行失败时，直接退出，不会继续往下执行
#用例1 测试hcloud的help命令
num=`expr $num + 1`
cmd=" --help"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "KooCLI(Koo Command Line Interface) Version" | grep "Copyright(C)" | grep "www.huaweicloud.com")
if [[ ! -n "$output" ]] || [[ ! -n "$result" ]]; then
  echo $cmd "failed"
  exit 1
fi  
echo -e "case"$num $cmd "finish\n"

#用例2 测试ecs的help命令
num=`expr $num + 1`
cmd=" ecs --help"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "ecs")
if [[ ! -n "$output" ]] || [[ ! -n "$result" ]]; then
  echo $cmd "failed"
  exit 1
fi  
echo -e "case"$num $cmd "finish\n"

#用例3 测试ecs CreateServers的help命令
num=`expr $num + 1`
cmd=" ecs CreateServers --help"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "Description")
if [[ ! -n "$output" ]] || [[ ! -n "$result" ]]; then
  echo $cmd "output is null"
  exit 1
fi  
echo -e "case"$num $cmd "finish\n"

echo -e "run" $num "cli help command successfully\n"