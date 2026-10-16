# ListActionsPipelineRuns

查询gitcode流水线运行记录

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v6/{{domain_id}}/api/pac/pipelines/actions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    **参数解释**：
    租户id。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --https_url
    required    string    body    **参数解释**：
    代码源地址。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --actor
    optional    string    body    **参数解释**：
    流水线创建者名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --branch
    optional    string    body    **参数解释**：
    代码源分支。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --event
    optional    string    body    **参数解释**：
    流水线触发类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --file_path
    optional    string    body    **参数解释**：
    文件所处路径。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --page
    optional    integer    body    **参数解释**：
    分页查询页码。
    **约束限制**：
    不涉及。
    **取值范围**：
    大于0。
    **默认取值**：
    不涉及。
  --page_size
    optional    string    body    **参数解释**：
    每页的查询数量。
    **约束限制**：
    不涉及。
    **取值范围**：
    固定20。
    **默认取值**：
    不涉及。
  --pipeline_name
    optional    string    body    **参数解释**：
    流水线名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --pipeline_run_name
    optional    string    body    **参数解释**：
    流水线运行人名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --status
    optional    string    body    **参数解释**：
    流水线运行状态。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListActionsPipelineRuns --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListActionsPipelineRuns --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actor": "value",
    "branch": "value",
    "event": "value",
    "file_path": "value",
    "https_url": "value",
    "page": 1,
    "page_size": "value",
    "pipeline_name": "value",
    "pipeline_run_name": "value",
    "status": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListActionsPipelineRuns --cli-profile=profileName --cli-jsonInput=request.json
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
