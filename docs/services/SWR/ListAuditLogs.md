# ListAuditLogs

获取上传下载的相关审计日志列表

- 云服务：SWR（SWR）
- 接口版本：v2
- 请求方式：`GET /v2/{{project_id}}/instances/{{instance_id}}/audit-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    企业仓库实例ID
  --operation
    required    string    query    类型，目前支持pull,delete,create
  --limit
    optional    integer    query    返回条数，默认为10，最大值为100。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
  --offset
    optional    integer    query    起始索引，默认值为0。**注意：offset和limit参数需要配套使用，offset必须为0或者为limit的倍数。**
```

## 请求示例

1. 执行 `hcloud SWR ListAuditLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud SWR ListAuditLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "operation": "value"
  }
}
```

```bash
hcloud SWR ListAuditLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  audit_logs.[N].id
    integer    Audit log ID
  audit_logs.[N].operation
    string    操作(e.g., create, update, delete)
  audit_logs.[N].resource_type
    string    资源类型
  audit_logs.[N].resource
    string    资源名称
  audit_logs.[N].username
    string    用户ID
  audit_logs.[N].op_time
    string    操作时间
  total
    integer    审计日志总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "audit_logs": [
    {
      "id": 138,
      "op_time": "2020-12-24T11:19:54.907Z",
      "operation": "pull",
      "resource": "library/ubuntu:sha256:22eb792e7202aee4895dc0ad09126c310161e4ca40d3cec70c32505cffee7f06",
      "resource_type": "artifact",
      "username": "robot$Clair-f279f0f6-45d9-11eb-b153-02550a00004a"
    },
    {
      "id": 137,
      "op_time": "2020-12-24T11:17:32.815Z",
      "operation": "pull",
      "resource": "library/ubuntu:sha256:22eb792e7202aee4895dc0ad09126c310161e4ca40d3cec70c32505cffee7f06",
      "resource_type": "artifact",
      "username": "robot$Clair-9dabde3d-45d9-11eb-83a4-02550a000048"
    },
    {
      "id": 136,
      "op_time": "2020-12-24T10:50:26.372Z",
      "operation": "pull",
      "resource": "library/ubuntu:sha256:22eb792e7202aee4895dc0ad09126c310161e4ca40d3cec70c32505cffee7f06",
      "resource_type": "artifact",
      "username": "robot$Clair-d4613172-45d5-11eb-a8bc-02550a000045"
    }
  ],
  "total": 3
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
