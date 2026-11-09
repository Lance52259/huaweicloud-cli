# ShowPluginInputs

查询插件输入配置

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/plugin-input`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ShowPluginInputs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ShowPluginInputs --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "display_name": "string",
    "plugin_attribution": "string",
    "plugin_name": "string",
    "version": "string",
    "version_attribution": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ShowPluginInputs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
[
  {
    "data": [
      {
        "default_value": "",
        "description": "用户在此处输入Shell命令",
        "extend_prop": {
          "api_options": null,
          "api_type": null,
          "disabled_conditions": null,
          "options": null,
          "visible_conditions": null
        },
        "front_data_prop": null,
        "label": "Shell命令",
        "layout_content": null,
        "name": "OFFICIAL_SHELL_SCRIPT_INPUT",
        "plugin_name": "official_shell_plugin",
        "required": "true",
        "type": "shell",
        "unique_id": "aac7e571b0d4462ba7962ce1735c4ec3",
        "validation": {
          "max_length": null,
          "min_length": null,
          "regex": null,
          "regex_message": null,
          "required_message": null
        },
        "version": "0.0.2",
        "workspace_id": "*"
      }
    ],
    "display_name": "执行Shell",
    "plugin_name": "official_shell_plugin"
  }
]
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
