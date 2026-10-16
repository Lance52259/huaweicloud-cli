# ListPlugins

查询插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/query-all`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --limit
    required    string    query    大小
  --offset
    required    string    query    偏移
  --business_type.[N]
    optional    array<string>    body    **参数解释**：
    业务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    - Build。
    - Gate。
    - Deploy。
    - Test。
    - Normal。
    **默认取值**：
    不涉及。
  --maintainer
    optional    string    body    **参数解释**：
    维护者。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --plugin_attribution
    optional    string    body    **参数解释**：
    插件属性。
    **约束限制**：
    不涉及。
    **取值范围**：
    - official：自定义插件。
    - custom：基础插件。
    **默认取值**：
    不涉及。
  --plugin_name
    optional    string    body    **参数解释**：
    可选的查询条件-插件名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --regex_name
    optional    string    body    **参数解释**：
    可选的查询条件-匹配名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline ListPlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListPlugins --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_type": [
      {}
    ],
    "maintainer": "value",
    "plugin_attribution": "value",
    "plugin_name": "value",
    "regex_name": "value"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline ListPlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "active": 1,
      "business_type": "Normal",
      "business_type_display_name": "通用",
      "description": "",
      "display_name": "basic_plugin",
      "icon_url": "",
      "maintainers": "",
      "op_time": "1699355741000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "single",
      "plugin_name": "basic_plugin",
      "refer_count": null,
      "runtime_attribution": "agent",
      "unique_id": "83edd75a8be5406496d9fc63ce6c984e",
      "usage_count": null,
      "version": "",
      "version_attribution": "init",
      "version_description": null,
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    },
    {
      "active": 0,
      "business_type": "Normal",
      "business_type_display_name": "通用",
      "description": "",
      "display_name": "apie_test",
      "icon_url": "",
      "maintainers": "",
      "op_time": "1699354371000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "multi",
      "plugin_name": "apie_test",
      "refer_count": 0,
      "runtime_attribution": "agent",
      "unique_id": "8287cdb4908741f889ed307d265677d1",
      "usage_count": null,
      "version": "0.0.2",
      "version_attribution": "formal",
      "version_description": "",
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    },
    {
      "active": 1,
      "business_type": "Gate",
      "business_type_display_name": "代码检查",
      "description": "",
      "display_name": "dasddasas",
      "icon_url": "",
      "maintainers": "",
      "op_time": "1699325617000",
      "op_user": "devcloud_devcloud_h00485561_01",
      "plugin_attribution": "custom",
      "plugin_composition_type": "single",
      "plugin_name": "asdasadsas",
      "refer_count": null,
      "runtime_attribution": "agent",
      "unique_id": "4fccd9e61c424d1298cc9e5f71e7c9e7",
      "usage_count": null,
      "version": "",
      "version_attribution": "init",
      "version_description": null,
      "workspace_id": "ce8df55870164338a72d7e828a966a2a"
    }
  ],
  "limit": 3,
  "offset": 0,
  "total": 32
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
