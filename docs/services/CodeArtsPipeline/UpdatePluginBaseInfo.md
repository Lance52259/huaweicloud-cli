# UpdatePluginBaseInfo

更新插件基本信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/update-info`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --business_type
    required    string    body    **参数解释**：
    扩展插件业务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --business_type_display_name
    required    string    body    **参数解释**：
    扩展插件业务类型展示名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --display_name
    required    string    body    **参数解释**：
    扩展插件展示名。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --plugin_name
    required    string    body    **参数解释**：
    扩展插件唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --description
    optional    string    body    **参数解释**：
    扩展插件描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --icon_url
    optional    string    body    **参数解释**：
    扩展插件图标URL。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --is_private
    optional    integer    body    **参数解释**：
    是否私有。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --maintainers
    optional    string    body    **参数解释**：
    维护者。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --plugin_composition_type
    optional    string    body    **参数解释**：
    标识是否为多个step组成的组。
    **约束限制**：
    不涉及。
    **取值范围**：
    - single：单step插件。
    - multi：组合插件。
    **默认取值**：
    不涉及。
  --region
    optional    string    body    **参数解释**：
    局点。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --runtime_attribution
    optional    string    body    **参数解释**：
    运行属性。
    **约束限制**：
    不涉及。
    **取值范围**：
    - agent：基于agent运行。
    - agentless：无需agent运行。
    **默认取值**：
    不涉及。
  --unique_id
    optional    string    body    **参数解释**：
    扩展插件UUID。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_type": "value",
    "business_type_display_name": "value",
    "description": "value",
    "display_name": "value",
    "icon_url": "value",
    "is_private": 1,
    "maintainers": "value",
    "plugin_composition_type": "value",
    "plugin_name": "value",
    "region": "value",
    "runtime_attribution": "value",
    "unique_id": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
true
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
