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
    "policy_document": "value",
    "policy_type": "value",
    "validate_policy_resource_type": "value"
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
