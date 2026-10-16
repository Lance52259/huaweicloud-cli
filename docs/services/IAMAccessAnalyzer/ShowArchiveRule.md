# ShowArchiveRule

检索有关存档规则的信息。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`GET /v5/analyzers/{{analyzer_id}}/archive-rules/{{archive_rule_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --archive_rule_id
    required    string    path    存档规则的唯一标识符。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ShowArchiveRule --cli-profile=profileName --analyzer_id=value --archive_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "archive_rule": {
    "created_at": "2023-09-07T08:35:41.997Z",
    "filters": [
      {
        "criterion": {
          "eq": [
            "iam:agency"
          ]
        },
        "key": "resource_type"
      }
    ],
    "id": "{archive_rule_id}",
    "name": "my-archive-rules",
    "updated_at": "2023-09-07T08:35:41.997Z",
    "urn": "AccessAnalyzer:{region_id}:{domain_id}:archiveRule:{analyzer_id}/{archive_rule_id}"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
