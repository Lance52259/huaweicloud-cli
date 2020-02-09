#!/bin/bash
#生成模板命令的用例
project_path=$1
num=0

#用例执行失败时，直接退出，不会继续往下执行
#用例1 测cli模板命令
num=`expr $num + 1`
cmd=" __generate__"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "generate cli yaml successfully")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

echo -e "run" $num "cli generate command successfully\n"