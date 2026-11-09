# ListControlViolations

列出组织里所有不合规的资源信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/governance/control-violations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --account_id
    optional    string    query    纳管账号ID。
  --organizational_unit_id
    optional    string    query    注册OU ID。
```

## 请求示例

```bash
hcloud RGC ListControlViolations --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  control_violations.[N].account_id
    string    纳管账号ID。
  control_violations.[N].account_name
    string    纳管账号名称。
  control_violations.[N].display_name
    string    控制策略显示名称。
  control_violations.[N].name
    string    控制策略名称。
  control_violations.[N].control_id
    string    控制策略ID。
  control_violations.[N].parent_organizational_unit_id
    string    父注册OU ID。
  control_violations.[N].parent_organizational_unit_name
    string    父注册OU名称。
  control_violations.[N].region
    string    区域名称。
  control_violations.[N].resource
    string    控制策略不合规资源。
  control_violations.[N].resource_name
    string    控制策略不合规资源的名称。
  control_violations.[N].resource_type
    string    控制策略不合规资源类型。
  control_violations.[N].service
    string    云服务名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "control_violations": [
    {
      "account_id": "string",
      "account_name": "string",
      "control_id": "string",
      "display_name": "string",
      "name": "string",
      "parent_organizational_unit_id": "string",
      "parent_organizational_unit_name": "string",
      "region": "string",
      "resource": "string",
      "resource_name": "string",
      "resource_type": "string",
      "service": "string"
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
