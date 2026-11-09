# ListManagedAccountsForParent

列出组织里某个注册OU下的所有纳管账号信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}/managed-accounts`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --managed_organizational_unit_id
    required    string    path    注册OU ID。
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud RGC ListManagedAccountsForParent --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  managed_accounts.[N].landing_zone_version
    string    纳管账号的Landing Zone版本。
  managed_accounts.[N].manage_account_id
    string    管理员账号ID。
  managed_accounts.[N].account_id
    string    纳管账号ID。
  managed_accounts.[N].account_name
    string    纳管账号名称。
  managed_accounts.[N].account_type
    string    纳管账号类型。
  managed_accounts.[N].owner
    string    纳管账号的创建来源，包括CUSTOM和RGC。
  managed_accounts.[N].state
    string    纳管账号状态。
  managed_accounts.[N].message
    string    错误状态描述信息。
  managed_accounts.[N].parent_organizational_unit_id
    string    父注册OU ID。
  managed_accounts.[N].parent_organizational_unit_name
    string    父注册OU名称。
  managed_accounts.[N].identity_store_user_name
    string    Identity Center用户名。
  managed_accounts.[N].blueprint_product_id
    string    模板ID。
  managed_accounts.[N].blueprint_product_version
    string    模板版本。
  managed_accounts.[N].blueprint_status
    string    模板部署状态，包括失败, 完成, 进行中。
  managed_accounts.[N].is_blueprint_has_multi_account_resource
    boolean    模板是否包含多账号资源。
  managed_accounts.[N].regions.[N].region
    string    区域名字。
  managed_accounts.[N].regions.[N].region_status
    string    区域的状态，取值为可用或者不可用。
  managed_accounts.[N].created_at
    string    纳管账号的创建时间。
  managed_accounts.[N].updated_at
    string    纳管账号的更新时间。
  page_info
    string    本页返回条目数量。
  page_info.next_marker
    string    在标签请求参数中使用以获取输出的下一部分。重复此操作，直到响应元素返回null。如果存在，则表示可用的输出比当前响应中包含的输出多。
  page_info.current_count
    integer    本页返回条目数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "managed_accounts": [
    {
      "account_id": "string",
      "account_name": "string",
      "account_type": "string",
      "blueprint_product_id": "string",
      "blueprint_product_version": "string",
      "blueprint_status": "string",
      "created_at": "2023-11-15T07:35:06.683Z",
      "identity_store_user_name": "string",
      "is_blueprint_has_multi_account_resource": "boolean",
      "landing_zone_version": "string",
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
      "updated_at": "2023-11-15T07:35:06.683Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "string"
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
