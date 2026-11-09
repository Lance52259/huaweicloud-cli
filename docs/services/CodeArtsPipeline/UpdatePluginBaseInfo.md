# UpdatePluginBaseInfo

更新插件基本信息

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/agent-plugin/update-info`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --skeleton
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
    "icon_url": "string",
    "is_private": 0,
    "maintainers": "string",
    "plugin_composition_type": "string",
    "plugin_name": "my-test-plugin",
    "region": "{region}",
    "runtime_attribution": "agent",
    "unique_id": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline UpdatePluginBaseInfo --cli-profile=profileName --cli-jsonInput=request.json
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
