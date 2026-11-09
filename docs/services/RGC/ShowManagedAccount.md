# ShowManagedAccount

查询组织里某个纳管账号信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-accounts/{{managed_account_id}}`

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
hcloud RGC ShowManagedAccount --cli-profile=profileName --managed_account_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  landing_zone_version
    string    纳管账号的Landing Zone版本。
  manage_account_id
    string    管理员账号ID。
  account_id
    string    纳管账号ID。
  account_name
    string    纳管账号名称。
  account_type
    string    纳管账号类型。
  owner
    string    纳管账号的创建来源，包括CUSTOM和RGC。
  state
    string    纳管账号状态。
  message
    string    错误状态描述信息。
  parent_organizational_unit_id
    string    父注册OU ID。
  parent_organizational_unit_name
    string    父注册OU名称。
  identity_store_user_name
    string    Identity Center用户名。
  blueprint_product_id
    string    模板ID。
  blueprint_product_version
    string    模板版本。
  blueprint_status
    string    模板部署状态，包括失败, 完成, 进行中。
  is_blueprint_has_multi_account_resource
    boolean    模板是否包含多账号资源。
  regions.[N].region
    string    区域名字。
  regions.[N].region_status
    string    区域的状态，取值为可用或者不可用。
  created_at
    string    纳管账号的创建时间。
  updated_at
    string    纳管账号的更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "account_id": "string",
  "account_name": "string",
  "account_type": "string",
  "blueprint_product_id": "string",
  "blueprint_product_version": "string",
  "blueprint_status": "string",
  "created_at": "2023-11-15T07:32:12.283Z",
  "identity_store_user_name": "string",
  "is_blueprint_has_multi_account_resource": "boolean",
  "manage_account_id": "string",
  "message": "string",
  "owner": "string",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string",
  "regions": [
    {
      "region": "string",
      "region_status": "string"
    }
  ],
  "state": "string",
  "updated_at": "2023-11-15T07:32:12.283Z"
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
