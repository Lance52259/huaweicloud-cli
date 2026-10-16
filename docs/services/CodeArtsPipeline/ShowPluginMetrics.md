# ShowPluginMetrics

查询插件指标配置

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/plugin-metrics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --[N].display_name
    required    string    body    **参数解释**：
    展示名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].plugin_attribution
    required    string    body    **参数解释**：
    插件属性。
    **约束限制**：
    不涉及。
    **取值范围**：
    - custom：自定义插件。
    - official：官方插件。
    **默认取值**：
    不涉及。
  --[N].plugin_name
    required    string    body    **参数解释**：
    插件名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].version
    required    string    body    **参数解释**：
    版本号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --[N].version_attribution
    optional    string    body    **参数解释**：
    版本属性。
    **约束限制**：
    不涉及。
    **取值范围**：
    - draft：草稿版本。
    - formal：正式版本。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ShowPluginMetrics --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ShowPluginMetrics --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "display_name": "value",
    "plugin_attribution": "value",
    "plugin_name": "value",
    "version": "value",
    "version_attribution": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ShowPluginMetrics --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data
    array    **参数解释**：
    扩展插件输出详细信息。
    **取值范围**：
    不涉及。
  data.output_key
    string    **参数解释**：
    定义的插件输出名称。
    **取值范围**：
    不涉及。
  data.output_value
    string    **参数解释**：
    定义的插件输出内容。
    **取值范围**：
    不涉及。
  data.plugin_name
    string    **参数解释**：
    扩展插件名称。
    **取值范围**：
    不涉及。
  data.unique_id
    string    **参数解释**：
    唯一ID。
    **取值范围**：
    不涉及。
  data.version
    string    **参数解释**：
    扩展插件版本号。
    **取值范围**：
    不涉及。
  data.workspace_id
    string    **参数解释**：
    租户ID。
    **取值范围**：
    不涉及。
  display_name
    string    **参数解释**：
    扩展插件展示名称。
    **取值范围**：
    不涉及。
  plugin_name
    string    **参数解释**：
    扩展插件名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "data": [
      {
        "output_key": "string",
        "output_value": "string",
        "plugin_name": "string",
        "unique_id": "string",
        "version": "string",
        "workspace_id": "string"
      }
    ],
    "display_name": "string",
    "plugin_name": "string"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
