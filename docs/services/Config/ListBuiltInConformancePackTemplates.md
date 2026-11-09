# ListBuiltInConformancePackTemplates

列举预定义的合规规则包的模板。

- 云服务：Config（Config）
- 接口版本：v1
- 请求方式：`GET /v1/resource-manager/conformance-packs/templates`
- 全局服务

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    选择接口返回的信息的语言，默认为"zh-cn"中文
  --limit
    optional    integer    query    最大的返回数量
  --marker
    optional    string    query    分页参数，通过上一个请求中返回的marker信息作为输入，获取当前页
  --template_key
    optional    string    query    预定义合规包模板名称。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud Config ListBuiltInConformancePackTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud Config ListBuiltInConformancePackTemplates --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "query": {
    "limit": 1,
    "marker": "value",
    "template_key": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud Config ListBuiltInConformancePackTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  value.[N].id
    string    预定义合规包模板ID。
  value.[N].template_key
    string    预定义合规包模板名称。
  value.[N].description
    string    预定义合规包模板描述。
  value.[N].template_body
    string    预定义合规包模板内容。
  value.[N].parameters.{*}.name
    string    预定义合规包模板参数名字。
  value.[N].parameters.{*}.description
    string    预定义合规包模板参数描述。
  value.[N].parameters.{*}.default_value
    object    预定义合规包模板参数默认值。
  value.[N].parameters.{*}.allowed_values.[N]
    array<object>    参数允许值。
  value.[N].parameters.{*}.minimum
    number    策略参数的最小值，当参数类型为Integer或Float时生效。
  value.[N].parameters.{*}.maximum
    number    策略参数的最大值，当参数类型为Integer或Float时生效。
  value.[N].parameters.{*}.min_items
    integer    策略参数的最小项数，当参数类型为Array时生效。
  value.[N].parameters.{*}.max_items
    integer    策略参数的最大项数，当参数类型为Array时生效。
  value.[N].parameters.{*}.min_length
    integer    策略参数的最小字符串长度或每项的最小字符串长度，当参数类型为String或Array时生效。
  value.[N].parameters.{*}.max_length
    integer    策略参数的最大字符串长度或每项的最大字符串长度，当参数类型为String或Array时生效。
  value.[N].parameters.{*}.pattern
    string    策略参数的字符串正则要求或每项的字符串正则要求，当参数类型为String或Array时生效。
  value.[N].parameters.{*}.type
    string    预定义合规包模板参数类型。
  page_info.current_count
    integer    当前页的资源数量
  page_info.next_marker
    string    下一页的marker
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "page_info": {
    "current_count": 1,
    "next_marker": null
  },
  "value": [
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
  ]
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
