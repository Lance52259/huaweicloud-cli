# AddingBackendInstancesV2

为指定的VPC通道添加后端实例

如果指定地址的后端实例已存在，则更新对应后端实例信息。如果请求体中包含多个重复地址的后端实例定义，则使用第一个定义。

引用负载通道类型的负载通道不支持添加或更新后端实例。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/vpc-channels/{{vpc_channel_id}}/members`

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
  --members.[N]
    required    array<string>    body    后端实例列表
```

## 请求示例

1. 执行 `hcloud APIG AddingBackendInstancesV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG AddingBackendInstancesV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "members": [
      {}
    ]
  },
  "path": {
    "instance_id": "value",
    "project_id": "value",
    "vpc_channel_id": "value"
  }
}
```

```bash
hcloud APIG AddingBackendInstancesV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  size
    integer    本次返回的列表长度
  total
    integer    满足条件的记录数
  members.[N]
    array<string>    本次查询到的云服务器列表
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "members": [
    {
      "create_time": "2020-07-23T09:13:24Z",
      "ecs_id": "3082720c-3c15-409c-9ae3-4983ddfb6a9d",
      "ecs_name": "APIGtest",
      "host": "192.168.2.25",
      "id": "683b6807cad54122a6777ad047a6178e",
      "is_backup": false,
      "member_group_id": "cf868f0224084710a1e188b7d3057c52",
      "member_group_name": "test",
      "port": 22,
      "status": 1,
      "vpc_channel_id": "105c6902457144a4820dff8b1ad63331",
      "weight": 1
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2004",
  "error_msg": "The parameter value is outside the allowable range,parameterName:weight. Please refer to the support documentation"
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
