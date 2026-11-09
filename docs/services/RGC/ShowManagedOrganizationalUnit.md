# ShowManagedOrganizationalUnit

查询在RGC服务里的注册OU信息。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`GET /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}`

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
hcloud RGC ShowManagedOrganizationalUnit --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  manage_account_id
    string    管理员账号ID。
  organizational_unit_id
    string    注册OU ID。
  organizational_unit_name
    string    注册OU名称。
  organizational_unit_status
    string    注册OU状态。
  organizational_unit_type
    string    组织单元类型。 * CORE - 基础组织单元 * CUSTOM - 组织单元 * ROOT - ROOT
  parent_organizational_unit_id
    string    父注册OU ID。
  parent_organizational_unit_name
    string    父注册OU名称。
  created_at
    string    注册OU的创建时间。
  landing_zone_version
    string    注册OU的Landing Zone版本。
  updated_at
    string    注册OU的更新时间。
  message
    string    错误信息描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-11-21T06:51:08.882Z",
  "manage_account_id": "string",
  "organizational_unit_id": "string",
  "organizational_unit_name": "string",
  "organizational_unit_status": "string",
  "organizational_unit_type": "CORE",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string",
  "updated_at": "2023-11-21T06:51:08.882Z"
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
