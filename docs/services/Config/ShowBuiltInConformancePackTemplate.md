# ShowBuiltInConformancePackTemplate

根据ID获取单个预定义合规规则包模板。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/conformance-packs/templates/{{template_id}}`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --template_id
    required    string    path    合规规则包模板ID。
```

## 请求示例

```bash
hcloud Config ShowBuiltInConformancePackTemplate --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    预定义合规包模板ID。
  template_key
    string    预定义合规包模板名称。
  description
    string    预定义合规包模板描述。
  template_body
    string    预定义合规包模板内容。
  parameters.{*}.name
    string    预定义合规包模板参数名字。
  parameters.{*}.description
    string    预定义合规包模板参数描述。
  parameters.{*}.default_value
    object    预定义合规包模板参数默认值。
  parameters.{*}.allowed_values.[N]
    array<object>    参数允许值。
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
    string    预定义合规包模板参数类型。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "description": "预定义合规包模板示例。",
  "id": "k0123456789",
  "parameters": {
    "listOfAllowedFlavors": {
      "allowed_values": [
        "STAT"
      ],
      "default_value": "STAT",
      "description": "The list of allowed flavor types.",
      "type": "Array"
    }
  },
  "template_body": "Omit it.",
  "template_key": "example-001.yaml"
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
