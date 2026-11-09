# ShowControlOperate

根据操作ID查询返回指定ID的操作状态。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/operation-control-status/{{operation_control_status_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --operation_control_status_id
    required    string    path    操作控制策略的请求ID。
```

## 请求示例

```bash
hcloud RGC ShowControlOperate --cli-profile=profileName --operation_control_status_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  control_operation.operation_control_status_id
    string    本次操作控制策略的ID。
  control_operation.operation_type
    string    操作类型，启用控制策略或禁用控制策略。
  control_operation.status
    string    控制策略实施的状态 SUCCEEDED | FAILED | IN_PROGRESS。
  control_operation.message
    string    控制策略实施失败的错误信息。
  control_operation.start_time
    string    操作开始的时间。
  control_operation.end_time
    string    操作结束的时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "control_operation": {
    "end_time": "string",
    "message": "string",
    "operation_control_status_id": "string",
    "operation_type": "string",
    "start_time": "string",
    "status": "string"
  }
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
