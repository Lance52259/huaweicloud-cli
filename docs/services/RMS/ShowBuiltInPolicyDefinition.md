# ShowBuiltInPolicyDefinition

根据策略ID查询单个内置策略

- 云服务：RMS（RMS）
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
hcloud RMS ShowBuiltInPolicyDefinition --cli-profile=profileName --policy_definition_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    策略id
  name
    string    策略名字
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
  parameters.{*}.name
    string    策略参数名字
  parameters.{*}.description
    string    策略参数描述
  parameters.{*}.allowed_values.[N]
    array<object>    策略参数允许值
  parameters.{*}.default_value
    string    策略参数默认值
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
