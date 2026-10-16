# ListBackendInstancesV2

查询指定VPC通道的后端实例列表。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/members`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --vpc_channel_id
    required    string    path    VPC通道的编号
  --limit
    optional    integer    query    每页显示的条目数量，条目数量小于等于0时，自动转换为20，条目数量大于500时，自动转换为500
  --member_group_id
    optional    string    query    后端服务器组编号
  --member_group_name
    optional    string    query    后端服务器组名称。
  --name
    optional    string    query    云服务器的名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --precise_search
    optional    string    query    指定需要精确匹配查找的参数名称，多个参数需要支持精确匹配时参数之间使用“,”隔开。
    
    目前支持name，member_group_name。
```

## 请求示例

1. 执行 `hcloud APIG ListBackendInstancesV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG ListBackendInstancesV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vpc_channel_id": "value"
  },
  "query": {
    "limit": 1,
    "member_group_id": "value",
    "member_group_name": "value",
    "name": "value",
    "offset": 1,
    "precise_search": "value"
  }
}
```

```bash
hcloud APIG ListBackendInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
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
  members.[N]
    array<string>    本次查询到的云服务器列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "members": [
    {
      "create_time": "2020-07-23T07:11:57Z",
      "ecs_id": "192.168.0.5",
      "ecs_name": "192.168.0.5",
      "health_status": "unhealthy",
      "host": "192.168.0.5",
      "id": "be63c6260a1043888187f84af39c9f0e",
      "is_backup": false,
      "member_group_id": "",
      "member_group_name": "",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 1
    },
    {
      "create_time": "2020-07-23T07:11:57Z",
      "ecs_id": "192.168.1.124",
      "ecs_name": "192.168.1.124",
      "health_status": "unhealthy",
      "host": "192.168.1.124",
      "id": "a57b13f1b89b417ca8acd76909e6df67",
      "is_backup": false,
      "member_group_id": "",
      "member_group_name": "",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "56a7d7358e1b42459c9d730d65b14e59",
      "weight": 2
    }
  ],
  "size": 2,
  "total": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2012",
  "error_msg": "Invalid parameter value,parameterName:name. Please refer to the support documentation"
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
  "error_code": "APIG.3023",
  "error_msg": "The VPC channel does not exist,id:56a7d7358e1b42459c9d730d65b14e59"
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
