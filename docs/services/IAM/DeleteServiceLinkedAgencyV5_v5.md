# DeleteServiceLinkedAgencyV5

该接口可以用于服务关联委托删除自己。

- 云服务：IAM（IAM）
- 接口版本：v5
- 请求方式：`DELETE /v5/service-linked-agencies/{{agency_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --agency_id
    required    string    path    委托或信任委托ID，长度为1到64个字符，只包含字母、数字和"-"的字符串。
```

## 请求示例

```bash
hcloud IAM DeleteServiceLinkedAgencyV5/v5 --cli-profile=profileName --agency_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 202）字段：

```text
  deletion_task_id
    string    删除任务ID。
```

## 输出示例

### 成功响应示例（HTTP 202）

```json
{
  "deletion_task_id": "task"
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
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
