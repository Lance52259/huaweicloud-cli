# CreatePluginDraft

创建插件草稿版本

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/create-draft`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --domain_id
    required    string    path    租户ID
  --business_type
    required    string    body    **参数解释**：
    业务类型。
    **约束限制**：
    仅支持输入大小写英文字母、数字、'-'、'_'。
    **取值范围**：
    1到50位字符。
    **默认取值**：
    不涉及。
  --business_type_display_name
    required    string    body    **参数解释**：
    插件业务类型展示名。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 构建。
    - 代码检查。
    - 部署。
    - 测试。
    - 通用。
    **默认取值**：
    不涉及。
  --description
    required    string    body    **参数解释**：
    插件描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --display_name
    required    string    body    **参数解释**：
    展示名。
    **约束限制**：
    仅支持输入大小写英文字母、中文、空格、数字、'-'、'_'、'.'。
    **取值范围**：
    1到50位字符。
    **默认取值**：
    不涉及。
  --plugin_name
    required    string    body    **参数解释**：
    插件名。
    **约束限制**：
    仅支持输入大小写英文字母、数字、'-'、'_'。
    **取值范围**：
    1到50位字符。
    **默认取值**：
    不涉及。
  --runtime_attribution
    required    string    body    **参数解释**：
    运行属性。
    **约束限制**：
    不涉及。
    **取值范围**：
    - agent：基于agent运行。
    - agentless：无需agent运行。
    **默认取值**：
    不涉及。
  --version
    required    string    body    **参数解释**：
    插件版本号。
    **约束限制**：
    必须是类似 x.xx.xx（例如：1.0.2） 的格式，其中：x 是 1 到 2 位的数字（范围 0 到 99）。xx 是点后跟随的数字部分，且每部分可以是 1 位或 2 位数字。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --execution_info.inner_execution_info.execution_type
    optional    string    body    **参数解释**：
    插件类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    CONTAINER, ZIP, SHELL, COMPOSITE。
    **默认取值**：
    不涉及。
  --execution_info.inner_execution_info.steps.[N].name
    optional    string    body    **参数解释**：
    任务名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --execution_info.inner_execution_info.steps.[N].task
    optional    string    body    **参数解释**：
    任务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --execution_info.inner_execution_info.steps.[N].variables.{*}
    optional    object    body    **参数解释**：
    参数信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --icon_url
    optional    string    body    **参数解释**：
    插件展示图标URL。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --input_info.[N].default_value
    optional    string    body    **参数解释**：
    插件输入配置的默认值，未填写时默认显示。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --input_info.[N].layout_content
    optional    string    body    **参数解释**：
    样式信息。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --input_info.[N].name
    optional    string    body    **参数解释**：
    插件输入配置的唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --input_info.[N].type
    optional    string    body    **参数解释**：
    插件输入配置的输入类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --input_info.[N].validation
    optional    string    body    **参数解释**：
    插件输入配置的输入内容的正则校验规则。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --is_private
    optional    integer    body    **参数解释**：
    是否私有插件。
    **约束限制**：
    不涉及。
    **取值范围**：
    - 1：私有插件。
    - 0：公开插件。
    **默认取值**：
    0。
  --maintainers
    optional    string    body    **参数解释**：
    插件维护者。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --manifest_version
    optional    string    body    **参数解释**：
    用于区分新旧版数据版本。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --output_info.[N].description
    optional    string    body    **参数解释**：
    插件输出配置的描述。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --output_info.[N].name
    optional    string    body    **参数解释**：
    插件输出配置的唯一标识。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --output_info.[N].source
    optional    string    body    **参数解释**：
    插件输出配置的源。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --output_info.[N].type
    optional    string    body    **参数解释**：
    插件输出配置的输出类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --output_info.[N].version
    optional    string    body    **参数解释**：
    插件输出版本号。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --plugin_composition_type
    optional    string    body    **参数解释**：
    插件的组合类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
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
  --unique_id
    optional    string    body    **参数解释**：
    扩展插件唯一ID。可以通过[查询插件版本详情](ShowPluginVersion.xml)接口，获取响应参数中unique_id。
    **约束限制**：
    不涉及。
    **取值范围**：
    32位字符，由数字和字母组成。
    **默认取值**：
    不涉及。
  --version_description
    optional    string    body    **参数解释**：
    插件小版本版本号说明。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
```

## 请求示例

1. 执行 `hcloud CodeArtsPipeline CreatePluginDraft --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline CreatePluginDraft --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "business_type": "value",
    "business_type_display_name": "value",
    "description": "value",
    "display_name": "value",
    "execution_info": {
      "inner_execution_info": {
        "execution_type": "value",
        "steps": [
          {
            "name": "value",
            "task": "value",
            "variables": {
              "{*}": "value"
            }
          }
        ]
      }
    },
    "icon_url": "value",
    "input_info": [
      {
        "default_value": "value",
        "layout_content": "value",
        "name": "value",
        "type": "value",
        "validation": "value"
      }
    ],
    "is_private": 1,
    "maintainers": "value",
    "manifest_version": "value",
    "output_info": [
      {
        "description": "value",
        "name": "value",
        "source": "value",
        "type": "value",
        "version": "value"
      }
    ],
    "plugin_composition_type": "value",
    "plugin_name": "value",
    "region": "value",
    "runtime_attribution": "value",
    "unique_id": "value",
    "version": "value",
    "version_description": "value"
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CodeArtsPipeline CreatePluginDraft --cli-profile=profileName --cli-jsonInput=request.json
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
