# UpdatePolicyAssignment

更新用户的合规规则

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`PUT /v1/resource-manager/domains/{{domain_id}}/policy-assignments/{{policy_assignment_id}}`
- 全局服务

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    帐号ID
  --policy_assignment_id
    required    string    path    规则ID
  --name
    required    string    body    规则名字
  --custom_policy.auth_type
    optional    string    body    自定义合规规则调用function方式
  --custom_policy.auth_value.{*}
    optional    object    body    method参数值，method为agency时，为{"agency_name":rms_fg_agency}, rms_fg_agency为授权Config调用FunctionGraph接口的委托名称
  --custom_policy.function_urn
    optional    string    body    自定义函数的urn
  --description
    optional    string    body    规则描述
  --parameters.{*}.value
    optional    object    body    规则参数值
  --period
    optional    string    body    触发周期值，可选值：One_Hour, Three_Hours, Six_Hours, Twelve_Hours, TwentyFour_Hours
  --policy_assignment_type
    optional    string    body    规则类型，包括预定义合规规则(builtin)和用户自定义合规规则(custom)
  --policy_definition_id
    optional    string    body    策略定义ID
  --policy_filter.region_id
    optional    string    body    区域ID
  --policy_filter.resource_id
    optional    string    body    资源ID
  --policy_filter.resource_provider
    optional    string    body    云服务名称
  --policy_filter.resource_type
    optional    string    body    资源类型
  --policy_filter.tag_key
    optional    string    body    标签键
  --policy_filter.tag_value
    optional    string    body    标签值
  --policy_filter_v2.exclude_tag_key_logic
    optional    string    body    参数exclude_tags的取值逻辑，例如exclude_tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  --policy_filter_v2.exclude_tags.[N].key
    optional    string    body    标签key
  --policy_filter_v2.exclude_tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --policy_filter_v2.region_ids.[N]
    optional    array<string>    body    区域ID列表
  --policy_filter_v2.resource_ids.[N]
    optional    array<string>    body    资源ID列表
  --policy_filter_v2.resource_types.[N]
    optional    array<string>    body    云服务列表
  --policy_filter_v2.tag_key_logic
    optional    string    body    参数tags的取值逻辑，例如tags设置了a:a和b:b，当取值AND时，表示规则仅对同时绑定了a:a和b:b的资源生效；当取值为OR时，表示规则对任何绑定了a:a或b:b的资源生效。
  --policy_filter_v2.tags.[N].key
    optional    string    body    标签key
  --policy_filter_v2.tags.[N].values.[N]
    optional    array<string>    body    标签值列表
  --tags.[N].key
    optional    string    body    键。最大长度128个unicode字符。 key符合3.1 KEY字符集规范。
  --tags.[N].value
    optional    string    body    值。每个值最大长度255个unicode字符。value符合3.2 VALUE字符集规范。
```

## 请求示例

1. 执行 `hcloud Config UpdatePolicyAssignment --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config UpdatePolicyAssignment --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "custom_policy": {
      "auth_type": "value",
      "auth_value": {
        "{*}": "value"
      },
      "function_urn": "value"
    },
    "description": "value",
    "name": "value",
    "parameters": {
      "{*}": {
        "value": "value"
      }
    },
    "period": "value",
    "policy_assignment_type": "value",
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
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "domain_id": "value",
    "policy_assignment_id": "value"
  }
}
```

```bash
hcloud Config UpdatePolicyAssignment --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created": "2020-11-20T07:03:00",
  "created_by": "custom",
  "description": "云硬盘未挂载给任何云服务器，视为“不合规”",
  "id": "5fb76a240f2daf0b9662a04d",
  "name": "volume-inuse-check",
  "parameters": {},
  "policy_definition_id": "5fa36558aa1e6afc05a3d0a7",
  "policy_filter": {
    "region_id": null,
    "resource_id": null,
    "resource_provider": "evs",
    "resource_type": "volumes",
    "tag_key": null,
    "tag_value": null
  },
  "state": "Enabled",
  "tags": [
    {
      "key": "tagkey",
      "value": "tagValue"
    }
  ],
  "target_id": null,
  "target_type": null,
  "updated": "2020-11-20T07:03:00"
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
