# ListDriftDetails

列出Landing Zone的所有漂移详细信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/drift-details`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
```

## 请求示例

```bash
hcloud RGC ListDriftDetails --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  drift_details.[N].managed_account_id
    string    管理员账号ID。
  drift_details.[N].drift_type
    string    漂移类型。
  drift_details.[N].drift_target_id
    string    漂移发生的纳管账号ID或注册OU ID。
  drift_details.[N].drift_target_type
    string    漂移目标类型，类型有account、ou和policy。
  drift_details.[N].drift_message
    string    漂移信息。
  drift_details.[N].parent_organizational_unit_id
    string    父注册OU ID。
  drift_details.[N].solve_solution
    string    漂移修复方法。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "drift_details": [
    {
      "drift_message": "string",
      "drift_target_id": "string",
      "drift_target_type": "string",
      "drift_type": "string",
      "managed_account_id": "string",
      "parent_organizational_unit_id": "string",
      "solve_solution": "string"
    }
  ]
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
