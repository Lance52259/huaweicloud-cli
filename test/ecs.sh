#!/bin/bash
#ecs服务的用例
project_path=$1
region=$2
num=0

#用例执行失败时，直接退出，不会继续往下执行
#用例1 CreateServers命令，创建一台云服务器，这里使用的是自定义的参数，测试的是奥丁环境的
num=`expr $num + 1`
cmd=" ecs CreateServers --availability-zone=br-iaas-odin1a --flavor-ref=c3.small.1 --image-ref=e63a6ffa-c71e-43df-8576-0a838627b7a6 --name=hcloud-cli --vpc-id=e142a9da-c2db-4cba-9a15-ab425748c2ff --nics.1.subnet-id=423ef46d-6eac-4cfa-9c78-cea28204a108 --root-volume-volumetype=SATA"
output=`$project_path$cmd`
echo $output
#output="{ \"job_id\": \"ff8080826f65078e016f83e5650b7783\", \"job_type\": \"createServer\", \"begin_time\": \"2020-01-08T06:44:06.537Z\", \"end_time\": \"2020-01-08T06:45:53.272Z\", \"status\": \"SUCCESS\", \"error_code\": null, \"fail_reason\": null, \"entities\": { \"sub_jobs_total\": 1, \"sub_jobs\": [ { \"job_id\": \"ff8080826f65078e016f83e565617786\", \"job_type\": \"createSingleServer\", \"begin_time\": \"2020-01-08T06:44:06.624Z\", \"end_time\": \"2020-01-08T06:45:44.214Z\", \"status\": \"SUCCESS\", \"error_code\": null, \"fail_reason\": null, \"entities\": { \"server_id\": \"997c2287-9362-4039-bcae-cfe44477a5de\" } } ] } }"
result=$(echo $output | grep "\"status\": \"SUCCESS\", \"error_code\": null, \"fail_reason\": null")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
#截取serverid用于后续删除server
serverid=`echo $output | grep -o "\"server_id\": \"[A-Za-z0-9]*-[A-Za-z0-9]*-[A-Za-z0-9]*-[A-Za-z0-9]*-[A-Za-z0-9]*\""|awk -F '\"' '{print $4}'`
echo serverid=$serverid
echo -e "case"$num $cmd "finish\n"

#用例2 ListServersDetails命令，查询云服务器详情
num=`expr $num + 1`
cmd=" ecs ListServersDetails --offset=1"
output=`$project_path$cmd`
#output="{ \"count\": \"22\", \"servers\": [ { \"index\": 0, \"id\": \"45fea18e-c9d3-4555-99c3-94add4af52a4\", \"name\": \"hcloud-xhj\", \"addresses\":\"192.168.0.167\", \"status\": \"ACTIVE\" } , { \"index\": 1, \"id\": \"997c2287-9362-4039-bcae-cfe44477a5de\", \"name\": \"hcloud-xhj\", \"addresses\":\"192.168.0.102\", \"status\": \"ACTIVE\" } , { \"index\": 2, \"id\": \"8b525bd7-06a2-4a35-a060-95d0f094887b\", \"name\": \"ecs-a910\", \"addresses\":\"192.168.0.37\", \"status\": \"ACTIVE\" } , { \"index\": 3, \"id\": \"dedb8886-af1d-40af-818d-ce22bc73966d\", \"name\": \"ecs-li\", \"addresses\":\"192.168.0.204,10.246.171.37\", \"status\": \"ACTIVE\" } , { \"index\": 4, \"id\": \"cc63706a-a5d9-4fd7-b064-1586c4b2bd42\", \"name\": \"hcloudTest4\", \"addresses\":\"192.168.0.182\", \"status\": \"ACTIVE\" } , { \"index\": 5, \"id\": \"c7a5a4d1-1d4f-4282-8f04-295513517c21\", \"name\": \"hcloudTest3\", \"addresses\":\"192.168.0.99\", \"status\": \"ACTIVE\" } , { \"index\": 6, \"id\": \"54ccfa15-d85f-401b-89a4-67b47c244483\", \"name\": \"hcloudTest2\", \"addresses\":\"192.168.0.150\", \"status\": \"ACTIVE\" } , { \"index\": 7, \"id\": \"626012f4-8f50-404b-a8dc-19caa73a8933\", \"name\": \"yjf\", \"addresses\":\"192.168.0.231\", \"status\": \"ACTIVE\" } , { \"index\": 8, \"id\": \"03e31d8e-92b0-4141-9ade-476de8e700ff\", \"name\": \"ecs-ae04\", \"addresses\":\"192.168.0.241\", \"status\": \"ACTIVE\" } , { \"index\": 9, \"id\": \"54686671-7640-412c-823e-48f0202272c2\", \"name\": \"ecs-a578-wwx547855\", \"addresses\":\"192.168.0.80\", \"status\": \"ACTIVE\" } , { \"index\": 10, \"id\": \"9f3a9979-b0c7-48ac-b26b-0ade10dcb6bd\", \"name\": \"z00444839-测试-勿删\", \"addresses\":\"192.168.0.3\", \"status\": \"ACTIVE\" } , { \"index\": 11, \"id\": \"62e4ef94-5c8a-4f2c-b0cc-289a6943310a\", \"name\": \"ecs-6308-zh\", \"addresses\":\"192.168.0.42\", \"status\": \"ACTIVE\" } , { \"index\": 12, \"id\": \"83a0a931-2f09-4e7b-ae66-85d5cfbec28c\", \"name\": \"ecs-470e\", \"addresses\":\"192.168.0.20\", \"status\": \"SHUTOFF\" } , { \"index\": 13, \"id\": \"a833ade0-6090-4a55-a28c-6c40ac3fb432\", \"name\": \"ecs-2278\", \"addresses\":\"192.168.0.152\", \"status\": \"ACTIVE\" } , { \"index\": 14, \"id\": \"78da382b-e9ed-47d9-9f04-f2500dc28f18\", \"name\": \"ecs-4357\", \"addresses\":\"192.168.4.45\", \"status\": \"SHUTOFF\" } , { \"index\": 15, \"id\": \"87543052-1af1-4a32-b76d-49ae0a2008b3\", \"name\": \"ecs-836632\", \"addresses\":\"192.168.1.11,192.168.4.108,10.246.165.197\", \"status\": \"SHUTOFF\" } , { \"index\": 16, \"id\": \"b27d9449-6d3a-4eed-9da1-ac71f7b2b58e\", \"name\": \"ecs-42df\", \"addresses\":\"192.168.1.191\", \"status\": \"ACTIVE\" } , { \"index\": 17, \"id\": \"ef093307-bf48-491a-9929-6f089c7224a6\", \"name\": \"ecs-42df\", \"addresses\":\"192.168.1.20\", \"status\": \"ACTIVE\" } , { \"index\": 18, \"id\": \"6e3bdce6-3483-446d-86cf-902cee576436\", \"name\": \"ecs-590d\", \"addresses\":\"192.168.1.30,10.246.164.190\", \"status\": \"ACTIVE\" } , { \"index\": 19, \"id\": \"2a3d6451-f4f7-4164-a21a-4d13296944f6\", \"name\": \"ecs-1c53\", \"addresses\":\"192.168.1.114\", \"status\": \"SHUTOFF\" } , { \"index\": 20, \"id\": \"2d5b5c66-50f8-40d3-b1e4-214e1a94abac\", \"name\": \"ecs-dcd1\", \"addresses\":\"192.168.1.197,10.246.164.181\", \"status\": \"SHUTOFF\" } , { \"index\": 21, \"id\": \"bff89164-1465-463f-9266-187e705f9888\", \"name\": \"lwx442409\", \"addresses\":\"192.168.1.123,10.246.164.196\", \"status\": \"ACTIVE\" } ] }"
echo $output
result=$(echo $output | grep "count"|grep "servers")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

#用例3 DeleteServers命令，删除一台云服务器
num=`expr $num + 1`
cmd=" ecs DeleteServers --servers.1.id=$serverid --delete_volume=true --delete_publicip=true"
output=`$project_path$cmd`
echo $output
result=$(echo $output | grep "job_id")
#echo $result
if [ ! -n "$result" ]; then
  echo $cmd "failed"
  exit 1
fi
echo -e "case"$num $cmd "finish\n"

echo -e "run" $num "cli ecs command successfully\n"