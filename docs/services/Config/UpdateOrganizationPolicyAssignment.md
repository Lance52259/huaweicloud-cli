# UpdateOrganizationPolicyAssignment

更新组织合规规则

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/organizations/{{organization_id}}/policy-assignments/{{organization_policy_assignment_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --organization_id
    required    string    path    组织ID。
  --organization_policy_assignment_id
    required    string    path    组织合规规则ID。
  --organization_policy_assignment_name
    required    string    body    组织合规规则名称
  --custom_policy_assignment_metadata.description
    optional    string    body    规则描述
  --custom_policy_assignment_metadata.function_urn
    optional    string    body    自定义函数的urn
  --custom_policy_assignment_metadata.parameters.{*}.value
    optional    object    body    规则参数值
  --custom_policy_assignment_metadata.period
    optional    string    body    触发周期
  --custom_policy_assignment_metadata.policy_filter.region_id
    optional    string    body    区域ID
  --custom_policy_assignment_metadata.policy_filter.resource_id
    optional    string    body    资源ID
  --custom_policy_assignment_metadata.policy_filter.resource_provider
    optional    string    body    云服务名称
  --custom_policy_assignment_metadata.policy_filter.resource_type
    optional    string    body    资源类型
  --custom_policy_assignment_metadata.policy_filter.tag_key
    optional    string    body    标签键
  --custom_policy_assignment_metadata.policy_filter.tag_value
    optional    string    body    标签值
  --custom_policy_assignment_metadata.policy_filter_v2.exclude_tag_key_logic
    optional    string    body    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  --custom_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].key
    optional    string    body    标签key
  --custom_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --custom_policy_assignment_metadata.policy_filter_v2.region_ids.[N]
    optional    array<string>    body    区域ID列表
  --custom_policy_assignment_metadata.policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    资源ID列表
  --custom_policy_assignment_metadata.policy_filter_v2.resource_types.[N]
    optional    array<string>    body    云服务列表
  --custom_policy_assignment_metadata.policy_filter_v2.tag_key_logic
    optional    string    body    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  --custom_policy_assignment_metadata.policy_filter_v2.tags.[N].key
    optional    string    body    标签key
  --custom_policy_assignment_metadata.policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    标签值列表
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
  --managed_policy_assignment_metadata.policy_filter_v2.exclude_tag_key_logic
    optional    string    body    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  --managed_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].key
    optional    string    body    标签key
  --managed_policy_assignment_metadata.policy_filter_v2.exclude_tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --managed_policy_assignment_metadata.policy_filter_v2.region_ids.[N]
    optional    array<string>    body    区域ID列表
  --managed_policy_assignment_metadata.policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    资源ID列表
  --managed_policy_assignment_metadata.policy_filter_v2.resource_types.[N]
    optional    array<string>    body    云服务列表
  --managed_policy_assignment_metadata.policy_filter_v2.tag_key_logic
    optional    string    body    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  --managed_policy_assignment_metadata.policy_filter_v2.tags.[N].key
    optional    string    body    标签key
  --managed_policy_assignment_metadata.policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    标签值列表
```

## 请求示例

1. 执行 `hcloud Config UpdateOrganizationPolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config UpdateOrganizationPolicyAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_policy_assignment_metadata": {
      "description": "value",
      "function_urn": "value",
      "parameters": {
        "{*}": {
          "value": "value"
        }
      },
      "period": "value",
      "policy_filter": {
        "region_id": "value",
        "resource_id": "value",
        "resource_provider": "value",
        "resource_type": "value",
        "tag_key": "value",
        "tag_value": "value"
      },
      "policy_filter_v2": {
        "exclude_tag_key_logic": "value",
        "exclude_tags": [
          {
            "key": "value",
            "values": [
              {}
            ]
          }
        ],
        "region_ids": [
          {}
        ],
        "resource_ids": [
          {}
        ],
        "resource_types": [
          {}
        ],
        "tag_key_logic": "value",
        "tags": [
          {
            "key": "value",
            "values": [
              {}
            ]
          }
        ]
      }
    },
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
      },
      "policy_filter_v2": {
        "exclude_tag_key_logic": "value",
        "exclude_tags": [
          {
            "key": "value",
            "values": [
              {}
            ]
          }
        ],
        "region_ids": [
          {}
        ],
        "resource_ids": [
          {}
        ],
        "resource_types": [
          {}
        ],
        "tag_key_logic": "value",
        "tags": [
          {
            "key": "value",
            "values": [
              {}
            ]
          }
        ]
      }
    },
    "organization_policy_assignment_name": "value"
  },
  "path": {
    "organization_id": "value",
    "organization_policy_assignment_id": "value"
  }
}
```

```bash
hcloud Config UpdateOrganizationPolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  created_at
    string    创建时间。
  description
    string    描述信息。
  organization_id
    string    组织ID。
  organization_policy_assignment_id
    string    组织合规规则ID。
  organization_policy_assignment_name
    string    组织合规规则名称。
  organization_policy_assignment_urn
    string    组织合规规则资源唯一标识。
  owner_id
    string    组织合规规则创建者。
  parameters
    object    规则参数。
  parameters.{*}
    string    -
  parameters.{*}.value
    object    规则参数值
  period
    string    触发周期。
  policy_definition_id
    string    策略ID。
  policy_filter
    string    -
  policy_filter.region_id
    string    区域ID
  policy_filter.resource_id
    string    资源ID
  policy_filter.resource_provider
    string    云服务名称
  policy_filter.resource_type
    string    资源类型
  policy_filter.tag_key
    string    标签键
  policy_filter.tag_value
    string    标签值
  policy_filter_v2
    string    -
  policy_filter_v2.exclude_tag_key_logic
    string    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_filter_v2.exclude_tags
    array    排除标签列表，排除标签列表比生效标签列表有更高的优先级
  policy_filter_v2.exclude_tags.key
    string    标签key
  policy_filter_v2.exclude_tags.values
    array    标签值列表
  policy_filter_v2.region_ids
    array    区域ID列表
  policy_filter_v2.resource_ids
    array    资源ID列表
  policy_filter_v2.resource_types
    array    云服务列表
  policy_filter_v2.tag_key_logic
    string    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  policy_filter_v2.tags
    array    生效标签列表
  policy_filter_v2.tags.key
    string    标签key
  policy_filter_v2.tags.values
    array    标签值列表
  updated_at
    string    更新时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "string",
  "description": "string",
  "organization_id": "string",
  "organization_policy_assignment_id": "string",
  "organization_policy_assignment_name": "string",
  "organization_policy_assignment_urn": "string",
  "owner_id": "string",
  "parameters": {
    "{*}": {
      "value": {}
    }
  },
  "period": "string",
  "policy_definition_id": "string",
  "policy_filter": {
    "region_id": "string",
    "resource_id": "string",
    "resource_provider": "string",
    "resource_type": "string",
    "tag_key": "string",
    "tag_value": "string"
  },
  "policy_filter_v2": {
    "exclude_tag_key_logic": "AND",
    "exclude_tags": [
      {
        "key": "string",
        "values": [
          "string"
        ]
      }
    ],
    "region_ids": [
      "string"
    ],
    "resource_ids": [
      "string"
    ],
    "resource_types": [
      "string"
    ],
    "tag_key_logic": "AND",
    "tags": [
      {
        "key": "string",
        "values": [
          "string"
        ]
      }
    ]
  },
  "updated_at": "string"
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
