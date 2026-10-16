# BatchDeleteApisV2

批量删除api。

- 云服务：APIG（APIG）
- 接口版本：v2
- 请求方式：`POST /v2/{{project_id}}/apigw/instances/{{instance_id}}/apis/batch-delete`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，在API网关控制台的“实例信息”中获取。
  --apis.[N]
    optional    array<string>    body    需要批量删除的api编号列表。
  --group_id
    optional    string    body    需要批量删除的api所属的分组编号
```

## 请求示例

1. 执行 `hcloud APIG BatchDeleteApisV2/v2 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APIG BatchDeleteApisV2/v2 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "apis": [
      {}
    ],
    "group_id": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud APIG BatchDeleteApisV2/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    本次待批量删除的API总数
  success_count
    integer    批量删除成功的API数量
  failure.api_id
    string    发布或下线失败的API ID
  failure.api_name
    string    发布或下线失败的APi名称
  failure.error_code
    string    发布或下线失败的错误码
  failure.error_msg
    string    发布或下线失败的错误信息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "failure": [
    {
      "api_id": "b20a5be94ded40cc8f2872ea3005cfb7",
      "error_code": "APIG.3002",
      "error_msg": "API b20a5be94ded40cc8f2872ea3005cfb7 does not exist"
    }
  ],
  "success_count": 1,
  "total_count": 2
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "APIG.2011",
  "error_msg": "Invalid parameter value: parameter action should be \"delete\""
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
  "error_msg": "The instance does not exist;id:f0fa1789-3b76-433b-a787-9892951c620ec"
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
