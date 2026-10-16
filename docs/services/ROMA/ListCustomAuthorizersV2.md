# ListCustomAuthorizersV2

查询自定义认证列表

- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/apic/instances/{{instance_id}}/authorizers`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --id
    optional    string    query    编号
  --limit
    optional    integer    query    每页显示的条目数量
  --name
    optional    string    query    名称
  --offset
    optional    integer    query    偏移量，表示从此偏移量开始查询，偏移量小于0时，自动转换为0
  --type
    optional    string    query    类型
```

## 请求示例

1. 执行 `hcloud ROMA ListCustomAuthorizersV2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA ListCustomAuthorizersV2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "type": "value"
  }
}
```

```bash
hcloud ROMA ListCustomAuthorizersV2 --cli-profile=profileName --cli-jsonInput=request.json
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
  authorizer_list.[N]
    array<string>    自定义认证列表
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authorizer_list": [
    {
      "authorizer_alias_uri": "",
      "authorizer_type": "LD",
      "authorizer_uri": "/test",
      "authorizer_version": "",
      "create_time": "2020-09-23T02:32:10Z",
      "id": "0d982c1ac3da493dae47627b6439fc5c",
      "identities": [
        {
          "location": "HEADER",
          "name": "header"
        }
      ],
      "name": "Authorizer_demo",
      "need_body": true,
      "roma_app_id": "98df09fb-d459-4cbf-83a7-2b55ca6f3d5d",
      "roma_app_name": "app-demo",
      "ttl": 5,
      "type": "FRONTEND",
      "user_data": "authorizer_test"
    }
  ],
  "size": 1,
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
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
  "error_code": "APIG.3030",
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620e"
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
