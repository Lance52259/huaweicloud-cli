# CheckNoNewAccess

校验策略是否有新访问权限。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/policies/check-no-new-access`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --existing_policy_document
    required    string    body    该策略JSON格式策略文档。
  --new_policy_document
    required    string    body    该策略JSON格式策略文档。
  --policy_type
    required    string    body    要校验的策略类型。
    - identity_policy：身份策略
    - agency_trust_policy：委托信任策略
    - bucket_policy：桶策略
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer CheckNoNewAccess --cli-profile=profileName --existing_policy_document=value --new_policy_document=value --policy_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  message
    string    更新后的策略是否允许新访问权限的消息。
  check_result
    string    检查新访问权限的结果。
    - pass：无新增访问权限
    - fail：有新增访问权限
  reasons.[N].description
    string    对访问权限检查结果的推理的描述。
  reasons.[N].statement_id
    string    新增权限statement的sid标识符。
  reasons.[N].statement_index
    integer    新增权限statement的index，从0开始。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "check_result": "fail",
  "message": "The modified permissions grant new access compared to your existing policy.",
  "reasons": [
    {
      "description": "New access in the statement with sid: {statement_sid}.",
      "statement_id": "{statement_sid}",
      "statement_index": 0
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
