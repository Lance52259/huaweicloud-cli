# UpdateOpsDatasetItem

该接口用于对指定评测集草稿版本中已存在的特定数据行进行修改，确保条目内容符合Schema结构校验。
适用场景：
- 样本内容完善：针对多轮对话或复杂数据集，补充缺失的字段信息或优化对话轮次逻辑。
- 业务数值更新：当底层业务逻辑变化导致原有的评测基准数据失效时，手动更新特定条目的预期输出。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/datasets/{{dataset_id}}/items/{{item_id}}`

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
  --item_id
    required    string    path    **参数解释：**
    评测集条目的ID。
    **约束限制：**
    由英文、数字、“-”、“_”组成，长度为1到64个字符。
    **取值范围：**
    1-64位字符。
    **默认取值：**
    不涉及。
  --turns.[N].fields.[N].key
    required    string    body    **参数解释：**
    字段的键名，需与评测集Schema中定义的字段名保持一致。
    **约束限制：**
    字符串长度为0到10000个字符。
    **取值范围：**
    符合Schema定义的Key字符串。
    **默认取值：**
    不涉及。
  --turns.[N].fields.[N].type
    required    string    body    **参数解释：**
    字段的数据存储类型，决定系统底层解析逻辑。
    **约束限制：**
    长度0到10000字符。
    **取值范围：**
    常见值如 string, integer, float, boolean, object 等。
    **默认取值：**
    不涉及。
  --turns.[N].fields.[N].value
    required    string    body    **参数解释：**
    字段承载的实际业务数据值。
    **约束限制：**
    长度0到10000字符。
    **取值范围：**
    根据type定义，需符合对应的解析要求。
    **默认取值：**
    不涉及。
  --turns.[N].fields.[N].content_type
    optional    string    body    **参数解释：**
    字段的内容表现形式，用于前端渲染或后端逻辑识别。
    **约束限制：**
    长度0到10000字符。
    **取值范围：**
    常见值如 text, markdown, image_url, file_path 等。
    **默认取值：**
    text。
  --turns.[N].fields.[N].id
    optional    string    body    **参数解释：**
    字段的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --turns.[N].fields.[N].required
    optional    boolean    body    **参数解释：**
    该字段在写入数据时是否必填。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：必填
    - false：可选
    **默认取值：**
    不涉及。
  --turns.[N].turn_id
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

1. 执行 `hcloud AgentArts UpdateOpsDatasetItem --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsDatasetItem --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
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
  },
  "path": {
    "dataset_id": "value",
    "item_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateOpsDatasetItem --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  item_id
    string    **参数解释：**
    更新成功的评测集条目ID。
    **取值范围：**
    1-64位字符。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "item_id": "69db711057456f5c7d422aa9"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
