# ShowBestPracticeStatus

查询最近一次的治理成熟度检测的状态。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/best-practice/status`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ShowBestPracticeStatus --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  operation_id
    string    操作Id
  status
    string    状态：进行中，成功，失败
  percentage_complete
    integer    检测进度
  error_messages.[N]
    array<string>    错误消息
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_messages": [],
  "operation_id": "string",
  "percentage_complete": 100,
  "status": "succeeded"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
