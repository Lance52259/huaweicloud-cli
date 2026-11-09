# GetServiceLinkedAgencyDeletionStatusV5

该接口可以用于获取服务关联委托删除状态。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`GET /v5/service-linked-agencies/deletion-task/{{deletion_task_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --deletion_task_id
    required    string    path    删除任务ID。
```

## 请求示例

```bash
hcloud IAM GetServiceLinkedAgencyDeletionStatusV5/v5 --cli-profile=profileName --deletion_task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status
    string    删除任务状态。
  reason
    string    删除失败的原因。
  agency_usage_list.[N].region
    string    区域名称。
  agency_usage_list.[N].resources.[N]
    array<string>    统一资源名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "status": "succeeded"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
