# ListStagePlugins

查询可选插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/relation/stage-plugins`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --category
    optional    string    body    **参数解释**：
    流水线类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --cloud_id
    optional    string    body    **参数解释**：
    局点ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --comp_extend_type
    optional    string    body    **参数解释**：
    组件类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --comp_id
    optional    string    body    **参数解释**：
    微服务ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --comp_name
    optional    string    body    **参数解释**：
    微服务名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --deploy_type
    optional    string    body    **参数解释**：
    部署类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --platform
    optional    string    body    **参数解释**：
    部署平台。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --publish_tab
    optional    string    body    **参数解释**：
    是否发布流水线。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --strategy_id
    optional    string    body    **参数解释**：
    策略ID。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --use_condition
    optional    string    body    **参数解释**：
    用于区分插件为流水线可使用/模板可使用。
    **约束限制**：
    不涉及。
    **取值范围**：
    - pipeline：流水线可使用。
    - template：模板可使用。
    **默认取值**：
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud CodeArtsPipeline ListStagePlugins --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListStagePlugins --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "category": "string",
    "cloud_id": "string",
    "comp_extend_type": "string",
    "comp_id": "string",
    "comp_name": "string",
    "deploy_type": "string",
    "platform": "string",
    "publish_tab": "string",
    "strategy_id": "string",
    "use_condition": "string"
  },
  "path": {
    "domain_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListStagePlugins --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "full_stage_plugins_item_list": [
    {
      "addables": null,
      "business_type": "Build",
      "cloneable": false,
      "conditions": null,
      "disabled": false,
      "display_name": "构建",
      "editable": false,
      "plugins_list": [
        {
          "all_steps": null,
          "description": "CloudBuild capabilities can be called on the pipeline for building.CloudBuild provides an easy-to-use, cloud-based build platform that supports multiple programming languages, helping you achieve continuous delivery, with shorter delivery period and higher delivery efficiency. With CloudBuild, you can create, configure, and run build tasks with a few clicks. CloudBuild also supports automation of code retrieval, building, and packaging, as well as real-time status monitoring.",
          "disabled": false,
          "display_name": "CloudBuild",
          "group_name": null,
          "group_type": null,
          "icon_url": "/api/v1/*/common/get-plugin-icon?object_key=official_devcloud_cloudBuild-d81c87f9977d4923a546d067a0001914-构建.png-ce8df55870164338a72d7e828a966a2a",
          "multi_step_editable": 0,
          "plugin_attribution": "official",
          "plugin_composition_type": "single",
          "plugin_name": "official_devcloud_cloudBuild",
          "runtime_attribution": "agent",
          "standard": true,
          "unique_id": "47d48e84-8a98-4ad1-8bc0-59c112a05c5b",
          "version_attribution": "formal"
        }
      ],
      "removable": false,
      "unique_id": "f44ca008-ae9b-45ee-905d-711429382c71"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
