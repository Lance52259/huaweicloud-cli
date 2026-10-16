# BatchCreateOpsDatasetItems

该接口用于向指定评测集的草稿态批量注入数据行，支持增量添加、覆盖更新或基于历史版本还原数据，并强制校验数据与Schema的符合性。
适用场景：
- 数据初始化：在创建评测集后，通过API批量导入首批业务数据或基准测试集。
- 版本回滚：当前草稿数据出现异常时，通过指定源版本ID将评测集内容恢复至特定历史快照。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/datasets/{{dataset_id}}/items`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --dataset_id
    required    string    path    **参数解释：**
    评测集的唯一标识符（ID）
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    由英文、数字、连字符(-)、下划线(_)组成的1-64位字符串。
    **默认取值：**
    无。
  --overwrite
    optional    boolean    query    **参数解释：**
    覆盖模式开关。用于控制在批量添加新条目之前，是否清空目标评测集（通常为草稿版）中的现有数据。
    **约束限制：**
    不涉及。
    **取值范围：**
    - `true`: 覆盖模式，先清空后添加。
    - `false`: 追加模式，在现有数据基础上新增。
    **默认取值：**
    false。
  --source_version_id
    optional    string    query    **参数解释：**
    源版本ID。在执行版本还原或基于特定版本批量添加数据的场景下，指定作为数据来源的历史版本标识。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    有效的版本ID字符串。
    **默认取值：**
    不涉及。
  --items.[N].turns.[N].fields.[N].key
    required    string    body    **参数解释：**
    字段的键名，需与评测集Schema中定义的字段名保持一致。
    **约束限制：**
    字符串长度为0到10000个字符。
    **取值范围：**
    符合Schema定义的Key字符串。
    **默认取值：**
    不涉及。
  --items.[N].turns.[N].fields.[N].type
    required    string    body    **参数解释：**
    字段的数据存储类型，决定系统底层解析逻辑。
    **约束限制：**
    长度0到10000字符。
    **取值范围：**
    常见值如 string, integer, float, boolean, object 等。
    **默认取值：**
    不涉及。
  --items.[N].turns.[N].fields.[N].value
    required    string    body    **参数解释：**
    字段承载的实际业务数据值。
    **约束限制：**
    长度0到10000字符。
    **取值范围：**
    根据type定义，需符合对应的解析要求。
    **默认取值：**
    不涉及。
  --items.[N].turns.[N].fields.[N].content_type
    optional    string    body    **参数解释：**
    字段的内容表现形式，用于前端渲染或后端逻辑识别。
    **约束限制：**
    长度0到10000字符。
    **取值范围：**
    常见值如 text, markdown, image_url, file_path 等。
    **默认取值：**
    text。
  --items.[N].turns.[N].fields.[N].id
    optional    string    body    **参数解释：**
    字段的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --items.[N].turns.[N].fields.[N].required
    optional    boolean    body    **参数解释：**
    该字段在写入数据时是否必填。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：必填
    - false：可选
    **默认取值：**
    不涉及。
  --items.[N].turns.[N].turn_id
    optional    string    body    **参数解释：**
    轮次的唯一标识符，不传时系统自动生成。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts BatchCreateOpsDatasetItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts BatchCreateOpsDatasetItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "items": [
      {
        "turns": [
          {
            "fields": [
              {
                "content_type": "value",
                "id": "value",
                "key": "value",
                "required": true,
                "type": "value",
                "value": "value"
              }
            ],
            "turn_id": "value"
          }
        ]
      }
    ]
  },
  "path": {
    "dataset_id": "value"
  },
  "query": {
    "overwrite": true,
    "source_version_id": "value"
  }
}
```

```bash
hcloud AgentArts BatchCreateOpsDatasetItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  item_ids.[N]
    array<string>    **参数解释：**
    系统为新创建的数据条目生成的唯一标识符列表。
    **取值范围：**
    符合数据库标识符规范的字符串列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "item_ids": [
    "550e8400-e29b-41d4-a716-446655440021",
    "550e8400-e29b-41d4-a716-446655440022"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
