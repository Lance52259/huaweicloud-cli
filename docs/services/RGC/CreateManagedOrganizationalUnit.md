# CreateManagedOrganizationalUnit

通过RGC服务在组织下创建OU，创建后的OU在RGC中状态为已注册。

- 云服务：RGC（RGC）
- 接口版本：v1
- 请求方式：`POST /v1/managed-organization/managed-organizational-units`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --name
    required    string    body    要分配给新组织单元的名称。
  --parent_id
    required    string    body    要在其中创建新组织单元的根或组织单元的唯一标识符。
```

## 请求示例

```bash
hcloud RGC CreateManagedOrganizationalUnit --cli-profile=profileName --name=value --parent_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 201）字段：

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
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "created_at": "2023-11-21T06:51:45.364Z",
  "manage_account_id": "string",
  "organizational_unit_id": "string",
  "organizational_unit_name": "string",
  "organizational_unit_status": "string",
  "organizational_unit_type": "CORE",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
