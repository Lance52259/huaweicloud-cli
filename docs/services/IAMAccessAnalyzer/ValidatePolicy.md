# ValidatePolicy

校验策略并返回结果列表。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/policies/validate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --X-Language
    optional    string    header    返回消息的语言，默认值为'zh-cn'。
    - zh-cn：中文
    - en-us：英文
  --limit
    optional    integer    query    单页最大结果数。
  --marker
    optional    string    query    页面标记。
  --policy_document
    required    string    body    该策略JSON格式策略文档。
  --policy_type
    required    string    body    要校验的策略类型。
    - identity_policy：身份策略
    - resource_policy：资源策略
    - service_control_policy：服务控制策略
    - resource_control_policy：资源控制策略
    - network_control_policy：网络控制策略
  --validate_policy_resource_type
    optional    string    body    要附加到资源策略的资源类型。
    - iam:agency： IAM委托
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud IAMAccessAnalyzer ValidatePolicy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IAMAccessAnalyzer ValidatePolicy --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "policy_document": "string",
    "policy_type": "identity_policy",
    "validate_policy_resource_type": "iam:agency"
  },
  "query": {
    "limit": 1,
    "marker": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IAMAccessAnalyzer ValidatePolicy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  findings.[N].finding_details
    string    一条本地化消息提供了如何解决该问题的指导。
  findings.[N].finding_type
    string    影响级别。
    - security_warning 安全：策略存在安全风险，可能是允许访问的权限过于宽松等导致。
    - error 错误：存在策略无法运行的错误，如语法错误、参数错误等。存在错误的情况下策略无法创建。
    - warning 警告：存在策略无法运行的警告，如参数取值类型不匹配等。存在警告的情况下策略可以创建。
    - suggestion 建议：不影响策略运行，但策略可能不能达到预期的效果。如存在空数组、空对象条件等。
  findings.[N].issue_code
    string    问题码提供了与此校验结果关联的问题的标识符。
  findings.[N].learn_more_link
    string    指向与此校验结果关联的相关文档的链接。
  findings.[N].locations.[N].path.[N].index
    integer    数组中的索引，从0开始。
  findings.[N].locations.[N].path.[N].key
    string    对象中的键。
  findings.[N].locations.[N].path.[N].substring.start
    integer    子字符串的起始索引，从0开始。0表示第一个字符。
  findings.[N].locations.[N].path.[N].substring.length
    integer    子字符串的长度。
  findings.[N].locations.[N].path.[N].value
    string    与对象中给定键关联的值。
  findings.[N].locations.[N].span.start.line
    integer    位置的行号，从1开始。
  findings.[N].locations.[N].span.start.column
    integer    位置的列号，从0开始。
  findings.[N].locations.[N].span.start.offset
    integer    策略中与位置对应的偏移量，从0开始。
  findings.[N].locations.[N].span.end.line
    integer    位置的行号，从1开始。
  findings.[N].locations.[N].span.end.column
    integer    位置的列号，从0开始。
  findings.[N].locations.[N].span.end.offset
    integer    策略中与位置对应的偏移量，从0开始。
  page_info.current_count
    integer    当前页中的项数。
  page_info.next_marker
    string    如果存在更多可用的输出，那么该值表示可用输出比当前响应中包含的更多。在后续调用此操作时，您可以在标记请求参数中使用此值，以获取输出的下一部分。您应该重复这个过程，直到next_marker返回为null。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "findings": [
    {
      "finding_details": "修复索引 0 第 1 行第 0 列的 JSON 语法错误。",
      "finding_type": "error",
      "issue_code": "JSON_SYNTAX_ERROR",
      "learn_more_link": "https://{endpoint}/section0",
      "locations": [
        {
          "path": [],
          "span": {
            "end": {
              "column": 1,
              "line": 1,
              "offset": 1
            },
            "start": {
              "column": 0,
              "line": 1,
              "offset": 0
            }
          }
        }
      ]
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": null
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
