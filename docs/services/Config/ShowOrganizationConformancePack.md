# ShowOrganizationConformancePack

根据ID获取单个组织合规规则包详情。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/organizations/{{organization_id}}/conformance-packs/{{conformance_pack_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --conformance_pack_id
    required    string    path    合规规则包ID。
  --organization_id
    required    string    path    组织ID。
```

## 请求示例

```bash
hcloud Config ShowOrganizationConformancePack --cli-profile=profileName --conformance_pack_id=value --organization_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  org_conformance_pack_id
    string    组织合规规则包ID。
  org_conformance_pack_name
    string    组织合规规则包名称。
  owner_id
    string    组织合规规则包创建者。
  organization_id
    string    组织ID
  org_conformance_pack_urn
    string    组织合规规则包资源唯一标识。
  excluded_accounts.[N]
    array<string>    排除配置合规包的帐号。
  vars_structure.[N].var_key
    string    参数名称。
  vars_structure.[N].var_value
    object    参数的值。
  created_at
    string    组织合规规则包创建时间。
  updated_at
    string    组织合规规则包更新时间。
  template_key
    string    预定义合规规则包模板名称。
  template_uri
    string    合规规则包模板OBS地址
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2023-02-28T09:39:19Z",
  "org_conformance_pack_id": "d02b7fa9d5a74e638c1402d0868f71fd",
  "org_conformance_pack_name": "org_conformance_pack_name-e35r",
  "org_conformance_pack_urn": "rms::a1b2c043fab784a45ad88f5ef6a4bdaas:organizationConformancePack:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
  "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
  "owner_id": "a1b2c043fab784a45ad88f5ef6a4bdaas",
  "updated_at": "2023-02-28T09:39:19Z"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
