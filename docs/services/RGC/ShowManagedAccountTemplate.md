# ShowManagedAccountTemplate

查询组织里某个纳管账号的模板信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-accounts/{{managed_account_id}}/blueprint`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --managed_account_id
    required    string    path    纳管账号ID。
```

## 请求示例

```bash
hcloud RGC ShowManagedAccountTemplate --cli-profile=profileName --managed_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  manage_account_id
    string    管理员账号ID。
  account_id
    string    纳管账号ID。
  account_name
    string    纳管账号名称。
  blueprint_product_id
    string    模板ID。
  blueprint_product_name
    string    模板名称。
  blueprint_product_version
    string    模板版本。
  blueprint_status
    string    模板部署状态，包括失败, 完成, 进行中。
  blueprint_product_impl_type
    string    模板实现类型。
  blueprint_product_impl_detail
    string    模板详情
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_id": "string",
  "account_name": "string",
  "blueprint_product_id": "string",
  "blueprint_product_impl_detail": "jsonString",
  "blueprint_product_impl_type": "string",
  "blueprint_product_name": "string",
  "blueprint_product_version": "string",
  "blueprint_status": "string",
  "manage_account_id": "string"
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
