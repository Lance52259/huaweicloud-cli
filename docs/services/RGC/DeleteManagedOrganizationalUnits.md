# DeleteManagedOrganizationalUnits

在组织里删除已注册OU。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`DELETE /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --managed_organizational_unit_id
    required    string    path    注册OU ID。
```

## 请求示例

```bash
hcloud RGC DeleteManagedOrganizationalUnits --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
