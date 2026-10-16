# ListManagedAccountsForParent

列出组织里某个注册OU下的所有纳管账号信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}/managed-accounts`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
