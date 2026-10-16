# RunActionsPipeline

运行gitcode流水线

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v6/{{domain_id}}/api/pac/pipelines/actions/run`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    **参数解释**：
    租户ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --access_token
    optional    string    body    **参数解释**：
    代码源访问权限token。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --branch
    optional    string    body    **参数解释**：
    代码源分支名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --commit_id
    optional    string    body    **参数解释**：
    代码源提交记录id。
    **约束限制**：
    不涉及。
    **取值范围**：
    40位字符。
    **默认取值**：
    不涉及。
  --encoding
    optional    string    body    **参数解释**：
    文件编码方式。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --file_content
    optional    string    body    **参数解释**：
    文件详情。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --file_path
    optional    string    body    **参数解释**：
    文件存储路径。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --https_url
    optional    string    body    **参数解释**：
    触发URL。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --tag
    optional    string    body    **参数解释**：
    代码源标签。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline RunActionsPipeline --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline RunActionsPipeline --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "access_token": "value",
    "branch": "value",
    "commit_id": "value",
    "encoding": "value",
    "file_content": "value",
    "file_path": "value",
    "https_url": "value",
    "tag": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline RunActionsPipeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_code
    string    -
  error_msg
    string    -
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
