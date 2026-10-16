# ShowAccessPreview

获取相关访问预览的信息。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers/{{analyzer_id}}/access-previews/{{access_preview_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --access_preview_id
    required    string    path    访问预览的唯一标识符。
  --analyzer_id
    required    string    path    分析器的唯一标识符。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ShowAccessPreview --cli-profile=profileName --access_preview_id=value --analyzer_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "access_preview": {
    "access_preview_id": "{access_preview_id}",
    "analyzer_id": "{analyzer_id}",
    "configurations": {
      "iam_agency": {
        "trust_policy": "{\"Version\":\"5.0\",\"Statement\":[{\"Condition\":{\"StringMatch\":{\"g:PrincipalOrgId\":[\"org_id\"]}},\"Action\":[\"sts:agencies:assume\",\"sts::tagSession\",\"sts::setSourceIdentity\"],\"Effect\":\"Allow\",\"Principal\":{\"IAM\":[\"dd...\"]}}]}"
      }
    },
    "created_at": "2023-09-07T07:26:23.440Z",
    "status": "completed"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
