# CreateOrganizationPolicyAssignment

创建或更新组织合规规则，如果规则名称已存在，则为更新操作。

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/organizations/{{organization_id}}/policy-assignments`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --organization_id
    required    string    path    组织ID。
  --organization_policy_assignment_name
    required    string    body    组织合规规则名称。
  --excluded_accounts.[N]
    optional    array<string>    body    需要排除配置规则的帐号。
  --managed_policy_assignment_metadata.description
    optional    string    body    规则描述。
  --managed_policy_assignment_metadata.parameters.{*}.value
    optional    object    body    规则参数值
  --managed_policy_assignment_metadata.period
    optional    string    body    触发周期。
  --managed_policy_assignment_metadata.policy_definition_id
    optional    string    body    预定义策略标识符。
  --managed_policy_assignment_metadata.policy_filter.region_id
    optional    string    body    区域ID
  --managed_policy_assignment_metadata.policy_filter.resource_id
    optional    string    body    资源ID
  --managed_policy_assignment_metadata.policy_filter.resource_provider
    optional    string    body    云服务名称
  --managed_policy_assignment_metadata.policy_filter.resource_type
    optional    string    body    资源类型
  --managed_policy_assignment_metadata.policy_filter.tag_key
    optional    string    body    标签键
  --managed_policy_assignment_metadata.policy_filter.tag_value
    optional    string    body    标签值
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud RMS CreateOrganizationPolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RMS CreateOrganizationPolicyAssignment --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "excluded_accounts": [
      {}
    ],
    "managed_policy_assignment_metadata": {
      "description": "string",
      "parameters": {
        "{*}": {
          "value": {}
        }
      },
      "period": "One_Hour",
      "policy_definition_id": "string",
      "policy_filter": {
        "region_id": "string",
        "resource_id": "string",
        "resource_provider": "string",
        "resource_type": "string",
        "tag_key": "string",
        "tag_value": "string"
      }
    },
    "organization_policy_assignment_name": "string"
  },
  "path": {
    "organization_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud RMS CreateOrganizationPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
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
