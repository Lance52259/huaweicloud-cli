# CreateOrganizationPolicyAssignment

创建或更新组织合规规则，如果规则名称已存在，则为更新操作。

- 云服务：RMS（RMS）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/organizations/{{organization_id}}/policy-assignments`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud RMS CreateOrganizationPolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RMS CreateOrganizationPolicyAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "excluded_accounts": [
      {}
    ],
    "managed_policy_assignment_metadata": {
      "description": "value",
      "parameters": {
        "{*}": {
          "value": "value"
        }
      },
      "period": "value",
      "policy_definition_id": "value",
      "policy_filter": {
        "region_id": "value",
        "resource_id": "value",
        "resource_provider": "value",
        "resource_type": "value",
        "tag_key": "value",
        "tag_value": "value"
      }
    },
    "organization_policy_assignment_name": "value"
  },
  "path": {
    "organization_id": "value"
  }
}
```

```bash
hcloud RMS CreateOrganizationPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
