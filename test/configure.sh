#!/bin/bash
#系统命令configure的用例

#AK、SK、project_id、region需要每个人单独配置
project_path=$1
AK=$2
SK=$3
project_id=$4
region=$5
num=0


#用例执行失败时，直接退出，不会继续往下执行
#用例1 测试configure init命令
num=`expr $num + 1`
echo region=$5

cmd=" configure init --access-key=$AK --secret-key=$SK --output=json --region=$region"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "successfully")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例2 测试configure show命令
num=`expr $num + 1`
cmd=" configure show --profile=default"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "region")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例3 测试configure set命令，修改现有profile的某个属性
num=`expr $num + 1`
cmd=" configure set --profile=default --project=$project_id"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "successfully")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例4 测试configure set命令，新建一个新的profile
num=`expr $num + 1`
cmd=" configure set --profile=test --access-key=$AK --secret-key=$SK --output=json --region=$region"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "successfully")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例5 测试configure list命令
num=`expr $num + 1`
cmd=" configure list"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "region")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例6 测试configure delete命令，删除一个存在的profile
num=`expr $num + 1`
cmd=" configure delete --profile=test"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "successfully")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例7 测试configure delete命令，删除一个不存在的profile
num=`expr $num + 1`
cmd=" configure delete --profile=cli"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "profile"|grep "not exist")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

echo -e "run" $num "cli configure command successfully\n"