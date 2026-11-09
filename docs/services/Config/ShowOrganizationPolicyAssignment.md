# ShowOrganizationPolicyAssignment

查询指定组织合规规则。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/organizations/{{organization_id}}/policy-assignments/{{organization_policy_assignment_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --organization_id
    required    string    path    组织ID。
  --organization_policy_assignment_id
    required    string    path    组织合规规则ID。
```

## 请求示例

```bash
hcloud Config ShowOrganizationPolicyAssignment --cli-profile=profileName --organization_id=value --organization_policy_assignment_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  owner_id
    string    组织合规规则创建者。
  organization_id
    string    组织ID。
  organization_policy_assignment_urn
    string    组织合规规则资源唯一标识。
  organization_policy_assignment_id
    string    组织合规规则ID。
  organization_policy_assignment_name
    string    组织合规规则名称。
  excluded_accounts.[N]
    array<string>    排除配置规则的帐号。
  description
    string    描述信息。
  period
    string    触发周期。
  policy_filter.region_id
    string    区域ID
  policy_filter.resource_provider
    string    云服务名称
  policy_filter.resource_type
    string    资源类型
  policy_filter.resource_id
    string    资源ID
  policy_filter.tag_key
    string    标签键
  policy_filter.tag_value
    string    标签值
  policy_filter_v2.region_ids.[N]
    array<string>    区域ID
  policy_filter_v2.resource_types.[N]
    array<string>    云服务类型，例如iam.users
  policy_filter_v2.resource_ids.[N]
    array<string>    资源ID
  policy_filter_v2.tag_key_logic
    string    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_filter_v2.tags.[N].key
    string    标签key
  policy_filter_v2.tags.[N].values.[N]
    array<string>    标签值
  policy_filter_v2.exclude_tag_key_logic
    string    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_filter_v2.exclude_tags.[N].key
    string    标签key
  policy_filter_v2.exclude_tags.[N].values.[N]
    array<string>    标签值
  parameters.{*}.value
    object    规则参数值
  policy_definition_id
    string    策略ID。
  created_at
    string    创建时间。
  updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2022-01-18T06:37:54.432Z",
  "description": "The ECS resource is non-compliant if the image it used is not in the allowed list.",
  "organization_id": "o-doxbpkzqsdd51ti1k27w2y8fitakrknp",
  "organization_policy_assignment_id": "d02b7fa9d5a74e638c1402d0868f71fd",
  "organization_policy_assignment_name": "allowed-images-by-id",
  "organization_policy_assignment_urn": "rms::e74e043fab784a45ad88f5ef6a4bcffc:organizationPolicyAssignment:o-doxbpkzqsdd51ti1k27w2y8fitakrknp/d02b7fa9d5a74e638c1402d0868f71fd",
  "owner_id": "e74e043fab784a45ad88f5ef6a4bcffc",
  "parameters": {},
  "period": null,
  "policy_definition_id": "5fa265c0aa1e6afc05a0ff07",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": "evs",
    "resource_type": "volumes",
    "tag_key": null,
    "tag_value": null
  },
  "updated_at": "2022-01-18T06:37:54.432Z"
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
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
