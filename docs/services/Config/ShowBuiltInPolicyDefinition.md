# ShowBuiltInPolicyDefinition

根据策略ID查询单个内置策略

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/policy-definitions/{{policy_definition_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --policy_definition_id
    required    string    path    策略ID
```

## 请求示例

```bash
hcloud Config ShowBuiltInPolicyDefinition --cli-profile=profileName --policy_definition_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    策略id
  name
    string    策略名字
  display_name
    string    策略展示名
  policy_type
    string    策略类型
  description
    string    策略描述
  policy_rule_type
    string    策略语法类型
  policy_rule
    object    策略规则
  trigger_type
    string    触发器类型，可选值：resource, period
  keywords.[N]
    array<string>    关键字
  default_resource_types.[N].provider
    string    云服务名称
  default_resource_types.[N].type
    string    资源类型
  parameters.{*}.name
    string    策略参数名字
  parameters.{*}.description
    string    策略参数描述
  parameters.{*}.allowed_values.[N]
    array<object>    策略参数允许值
  parameters.{*}.default_value
    string    策略参数默认值
  parameters.{*}.minimum
    number    策略参数的最小值，当参数类型为Integer或Float时生效。
  parameters.{*}.maximum
    number    策略参数的最大值，当参数类型为Integer或Float时生效。
  parameters.{*}.min_items
    integer    策略参数的最小项数，当参数类型为Array时生效。
  parameters.{*}.max_items
    integer    策略参数的最大项数，当参数类型为Array时生效。
  parameters.{*}.min_length
    integer    策略参数的最小字符串长度或每项的最小字符串长度，当参数类型为String或Array时生效。
  parameters.{*}.max_length
    integer    策略参数的最大字符串长度或每项的最大字符串长度，当参数类型为String或Array时生效。
  parameters.{*}.pattern
    string    策略参数的字符串正则要求或每项的字符串正则要求，当参数类型为String或Array时生效。
  parameters.{*}.type
    string    策略参数类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "ECS资源具有公网IP，视为“不合规”",
  "id": "5f8d5428ffeecc14f1fb5205",
  "keywords": [
    "ecs"
  ],
  "name": "ecs-instance-no-public-ip",
  "parameters": {},
  "policy_rule": {
    "allOf": [
      {
        "comparator": "equals",
        "pattern": "ecs",
        "value": "${resource().provider}"
      },
      {
        "comparator": "equals",
        "pattern": "cloudservers",
        "value": "${resource().type}"
      },
      {
        "comparator": "greater",
        "pattern": 0,
        "value": "${length(filter(resource().properties.addresses, lambda x: equals(x.OsExtIpsType, 'floating')))}"
      }
    ]
  },
  "policy_rule_type": "dsl",
  "policy_type": "builtin"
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
