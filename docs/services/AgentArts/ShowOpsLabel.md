# ShowOpsLabel

该接口用于获取标签的详细信息，包括标签名称、类型、描述和关联的标注项，适用于标签详情查看和标签管理的场景。
适用场景：
- 查看标签的完整配置信息和关联内容。
- 审核和验证标签的使用范围和限制。
- 标签系统维护和数据质量检查。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/labels/{{label_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --label_id
    required    string    path    **参数解释：**
    标签的唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsLabel --cli-profile=profileName --label_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    满足查询条件的标签总数量。
    **取值范围：**
    0到1000000。
  labels.[N].label_id
    string    **参数解释：**
    标注的唯一标识符（ID）。
    **取值范围：**
    不涉及。
  labels.[N].creator_id
    string    **参数解释：**
    创建该标注的用户唯一ID。
    **取值范围：**
    不涉及。
  labels.[N].creator
    string    **参数解释：**
    创建者的名称或账号信息。
    **取值范围：**
    不涉及。
  labels.[N].name
    string    **参数解释：**
    标注的显示名称。
    **取值范围：**
    不涉及。
  labels.[N].content_type
    string    **参数解释：**
    标注的内容类型（如分类category 等）。
    **取值范围：**
    不涉及。
  labels.[N].description
    string    **参数解释：**
    关于该标注的详细说明或补充信息。
    **取值范围：**
    不涉及。
  labels.[N].enums.[N].id
    string    **参数解释：**
    标签值的唯一标识符（ID）。
    **约束限制：**
    字符串长度0-100。
    **取值范围：**
    字符长度0-100。
    **默认值：**
    不涉及
  labels.[N].enums.[N].tag_value_name
    string    **参数解释：**
    标签面向用户展示的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  labels.[N].enums.[N].status
    string    **参数解释：**
    标签项状态。
    **约束限制：**
    可选，必须为枚举值之一。
    **取值范围：**
    - ACTIVE：启用
    - INACTIVE：停用
    **默认取值：**
    ACTIVE（不传默认为启用）。
  labels.[N].enums.[N].color
    string    **参数解释：**
    标签项展示颜色。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~1000。
    **默认取值：**
    不涉及。
  labels.[N].enums.[N].order
    integer    **参数解释：**
    标签项排序序号，数值越小展示越靠前（按升序排列）。
    **约束限制：**
    可选，非负整数。
    **取值范围：**
    0~10000。
    **默认取值：**
    0（不传时默认为0，按添加顺序展示）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "labels": [
    {
      "content_type": "category",
      "creator": "creator",
      "creator_id": "b691749589164e26a276ad287100cc79",
      "description": "",
      "enums": [
        {
          "display_name": "test",
          "id": "bff361a2-8b57-46cc-8259-faba0dae34e4"
        }
      ],
      "label_id": "bff361a2-8b57-46cc-8259-faba0dae34e4",
      "name": "name"
    }
  ],
  "total_count": 25
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400001",
  "error_msg": "请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
