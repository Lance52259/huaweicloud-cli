# ListBasePluginsNewPost

分页查询可选插件列表

- 云服务：CodeArtsPipeline（CodeArtsPipeline）
- 接口版本：v2
- 请求方式：`POST /v1/{{domain_id}}/relation/plugins`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --domain_id
    required    string    path    租户ID
  --limit
    required    integer    query    大小
  --offset
    required    integer    query    偏移
  --business_type
    optional    string    body    **参数解释**：
    业务类型。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --input_repo_type
    optional    string    body    **参数解释**：
    用于区分源的代码仓类型codehub/gitlab/github等。
    **约束限制**：
    不涉及。
    **取值范围**：
    - codehub。
    - gitee。
    - github。
    - gitcode。
    - gitlab。
    **默认取值**：
    不涉及。
  --input_source_type
    optional    string    body    **参数解释**：
    用于区分单源/多源的情况。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --regex_name
    optional    string    body    **参数解释**：
    匹配名称。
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

执行 `hcloud CodeArtsPipeline ListBasePluginsNewPost --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CodeArtsPipeline ListBasePluginsNewPost --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "business_type": "value",
    "input_repo_type": "value",
    "input_source_type": "value",
    "regex_name": "value",
    "use_condition": "value"
  },
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud CodeArtsPipeline ListBasePluginsNewPost --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "business_type": "Gate",
    "cloneable": false,
    "conditions": null,
    "disabled": false,
    "display_name": "代码检查",
    "editable": false,
    "plugins_list": [
      {
        "all_steps": null,
        "description": "",
        "disabled": false,
        "display_name": "1030测试",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "single",
        "plugin_name": "132132132231",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "1bfe2cd6b6f44fe3a918768e0391144f",
        "version_attribution": "formal"
      },
      {
        "all_steps": null,
        "description": "test",
        "disabled": false,
        "display_name": "插件发布",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "multi",
        "plugin_name": "create_test_2",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "84b6d96b240644b8a9c529981759a6d2",
        "version_attribution": "formal"
      },
      {
        "all_steps": null,
        "description": "test",
        "disabled": false,
        "display_name": "插件创建测试",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "multi",
        "plugin_name": "create_test.plugin_draft",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "816c527f9ba34904b84823718633ecdf",
        "version_attribution": "draft"
      },
      {
        "all_steps": null,
        "description": "插件版本描述测试",
        "disabled": false,
        "display_name": "插件版本描述测试",
        "group_name": null,
        "group_type": null,
        "icon_url": "",
        "location": "pipeline,service",
        "manifest_version": "3",
        "multi_step_editable": 1,
        "plugin_attribution": "custom",
        "plugin_composition_type": "single",
        "plugin_name": "plugin_version_test",
        "publisher_unique_id": null,
        "runtime_attribution": "agent",
        "unique_id": "6e7a5fe5e7214ce6858087357a4bf79b",
        "version_attribution": "formal"
      }
    ],
    "removable": false,
    "unique_id": "032ad7e2-5e19-4e90-8517-0958deb89e12"
  },
  "limit": 4,
  "offset": 0,
  "total": 246
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
