# CreatePluginVersion

创建插件版本

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/create`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline CreatePluginVersion --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline CreatePluginVersion --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_type": "Build",
    "business_type_display_name": "构建",
    "description": "这是一个测试插件",
    "display_name": "测试插件",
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
    "icon_url": "string",
    "input_info": [
      {
        "default_value": "string",
        "layout_content": "string",
        "name": "string",
        "type": "string",
        "validation": "string"
      }
    ],
    "is_private": 0,
    "maintainers": "string",
    "manifest_version": "string",
    "output_info": [
      {
        "description": "string",
        "name": "string",
        "source": "string",
        "type": "string",
        "version": "string"
      }
    ],
    "plugin_composition_type": "string",
    "plugin_name": "my-test-plugin",
    "region": "{region}",
    "runtime_attribution": "agent",
    "unique_id": "string",
    "version": "0.0.1",
    "version_description": "版本0.0.1，新增改动"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline CreatePluginVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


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
