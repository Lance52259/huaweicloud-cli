# CreateOpsDataset

该接口用于创建结构化评测集，支持定义评测集的字段，为Agent的评估任务提供标准化的数据来源。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/datasets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --name
    required    string    body    **参数解释：**
    评测集的名称。
    **约束限制：**
    字符串长度2-50字符，租户内唯一。
    **取值范围：**
    支持中英文、数字、下划线（_）、中划线（-）和空格，长度2-50字符，但不允许以空格开头或结尾。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    评测集的用途及业务背景描述。
    **约束限制：**
    长度0-200字符。
    **取值范围：**
    任意字符串。
    **默认取值：**
    不涉及。
  --schemas.[N].content_type
    optional    string    body    **参数解释：**
    字段的内容类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - text：纯文本
    - image：图片
    - audio：音频
    - video：视频
    - file：文件
    **默认取值：**
    不涉及。
  --schemas.[N].description
    optional    string    body    **参数解释：**
    该字段的具体业务含义说明。
    **约束限制：**
    1-200字符。
    **取值范围：**
    任意说明性文本。
    **默认取值：**
    不涉及。
  --schemas.[N].id
    optional    string    body    **参数解释：**
    字段的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --schemas.[N].is_required
    optional    boolean    body    **参数解释：**
    标识该字段在写入数据时是否必填。
    **约束限制：**
    布尔值。
    **取值范围：**
    true：必填。
    false：可选。
    **默认取值：**
    false。
  --schemas.[N].name
    optional    string    body    **参数解释：**
    评测集字段的唯一标识符。
    **约束限制：**
    必须以字母开头，仅支持字母、数字、下划线。
    **取值范围：**
    1-50字符，正则 ^[a-zA-Z][a-zA-Z0-9_]*$。
    **默认取值：**
    不涉及。
  --schemas.[N].type
    optional    string    body    **参数解释：**
    字段的数据存储与校验类型。
    **约束限制：**
    必填；必须在预定义的枚举值中选择。
    **取值范围：**
    String, Integer, Float, Boolean。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
  --use_default_schema
    optional    boolean    body    **参数解释：**
    是否使用平台默认的字段定义。为true时使用默认Schema，此时可不传schemas。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：使用默认字段定义
    - false：使用自定义字段定义
    **默认取值：**
    false。
```

## 请求示例

1. 执行 `hcloud AgentArts CreateOpsDataset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateOpsDataset --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "name": "value",
    "schemas": [
      {
        "content_type": "value",
        "description": "value",
        "id": "value",
        "is_required": true,
        "name": "value",
        "type": "value"
      }
    ],
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "use_default_schema": true
  }
}
```

```bash
hcloud AgentArts CreateOpsDataset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    创建成功后系统生成的评测集唯一标识符，可用于后续的查询、更新或删除操作。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "550e8400-e29b-41d4-a716-446655440002"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
