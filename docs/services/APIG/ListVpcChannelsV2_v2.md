# ListVpcChannelsV2

查询VPC通道列表

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --dict_code
    optional    string    query    VPC通道的字典编码
    
    支持英文，数字，特殊字符（-_.）
    
    暂不支持
  --id
    optional    string    query    VPC通道的编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --member_group_id
    optional    string    query    后端服务器组编号
  --member_group_name
    optional    string    query    后端服务器组名称
  --member_host
    optional    string    query    后端服务地址。默认精确查询，不支持模糊查询。
  --member_port
    optional    integer    query    后端服务器端口
  --name
    optional    string    query    VPC通道的名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。
    
    目前支持name，member_group_name。
  --vpc_channel_type
    optional    string    query    vpc通道类型：
    - builtin：服务器类型
    - microservice： 微服务类型
    - reference：引用负载通道类型
```

## 请求示例

1. 执行 `hcloud APIG ListVpcChannelsV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListVpcChannelsV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dict_code": "value",
    "id": "value",
    "limit": 1,
    "member_group_id": "value",
    "member_group_name": "value",
    "member_host": "value",
    "member_port": 1,
    "name": "value",
    "offset": 1,
    "precise_search": "value",
    "vpc_channel_type": "value"
  }
}
```

```bash
hcloud APIG ListVpcChannelsV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  vpc_channels.[N]
    array<string>    本次查询到的VPC通道列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 2,
  "total": 2,
  "vpc_channels": [
    {
      "balance_strategy": 1,
      "create_time": "2020-07-23T07:24:33Z",
      "dict_code": "",
      "id": "105c6902457144a4820dff8b1ad63331",
      "member_groups": [],
      "member_type": "ip",
      "microservice_info": {
        "cce_info": {
          "app_name": "",
          "cluster_id": "",
          "cluster_name": "",
          "namespace": "",
          "workload_type": ""
        },
        "create_time": "",
        "cse_info": {
          "cse_app_id": "",
          "engine_id": "",
          "engine_name": "",
          "register_address": "",
          "service_id": "",
          "service_name": ""
        },
        "id": "",
        "instance_id": "",
        "service_type": "",
        "update_time": ""
      },
      "name": "channel 1",
      "port": 8080,
      "status": 1,
      "type": 2
    },
    {
      "balance_strategy": 2,
      "create_time": "2020-07-23T07:11:57Z",
      "dict_code": "",
      "id": "56a7d7358e1b42459c9d730d65b14e59",
      "member_groups": [],
      "member_type": "ip",
      "microservice_info": {
        "cce_info": {
          "app_name": "testapp",
          "cluster_id": "ab1485b4f91b45abbcd560be591f7309",
          "cluster_name": "cce-test",
          "namespace": "default",
          "workload_type": "deployment"
        },
        "create_time": "2020-07-23T07:11:57.244829604Z",
        "cse_info": {
          "cse_app_id": "",
          "engine_id": "",
          "engine_name": "",
          "register_address": "",
          "service_id": "",
          "service_name": ""
        },
        "id": "9483afa235be45158a70c19ab817ac65",
        "instance_id": "eddc4d25480b4cd6b512f270a1b8b341",
        "service_type": "CCE",
        "update_time": "2020-07-23T07:11:57.244829604Z"
      },
      "name": "channel 2",
      "port": 8088,
      "status": 1,
      "type": 3
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "The request parameters must be specified,parameterName:name. Please refer to the support documentation"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "APIG.1002",
  "error_msg": "Incorrect token or token resolution failed"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "APIG.1005",
  "error_msg": "No permissions to request this method"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:eddc4d25480b4cd6b512f270a1b8b341"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "APIG.9999",
  "error_msg": "System error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
