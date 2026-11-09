# ListManagedOrganizationalUnits

列举控制策略生效的注册OU信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-organizational-units`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --control_id
    optional    string    query    控制策略ID。
  --limit
    optional    integer    query    分页页面的最大值。
  --marker
    optional    string    query    页面标记。
```

## 请求示例

```bash
hcloud RGC ListManagedOrganizationalUnits --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  managed_organizational_units.[N]
    array<string>    注册OU信息。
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
  "managed_organizational_units": [
    {
      "created_at": "string",
      "landing_zone_version": "string",
      "manage_account_id": "string",
      "message": "string",
      "organizational_unit_id": "string",
      "organizational_unit_name": "string",
      "organizational_unit_status": "string",
      "organizational_unit_type": "string",
      "parent_organizational_unit_id": "string",
      "parent_organizational_unit_name": "string",
      "updated_at": "string"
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
