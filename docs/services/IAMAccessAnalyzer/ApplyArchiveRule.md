# ApplyArchiveRule

以追溯方式将存档规则应用于符合存档规则条件的现有结果。

- 云服务：IAMAccessAnalyzer（IAMAccessAnalyzer）
- 接口版本：v1
- 请求方式：`POST /v5/analyzers/{{analyzer_id}}/archive-rules/{{archive_rule_id}}/apply`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --analyzer_id
    required    string    path    分析器的唯一标识符。
  --archive_rule_id
    required    string    path    存档规则的唯一标识符。
```

## 请求示例

```bash
hcloud IAMAccessAnalyzer ApplyArchiveRule --cli-profile=profileName --analyzer_id=value --archive_rule_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例


## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
