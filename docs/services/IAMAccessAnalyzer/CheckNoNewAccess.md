# CheckNoNewAccess

校验策略是否有新访问权限。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/policies/check-no-new-access`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
