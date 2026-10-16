# UpdateOpsLabel

该接口用于更新标签信息，支持修改标签名称、描述和标注项，适用于标签内容维护和完善的场景。
适用场景：
- 更新标签的描述信息以反映最新使用场景。
- 添加或修改标签的支持选项和枚举值。
- 修正标签配置以适应业务需求变化。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/labels/{{label_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --label_id
    required    string    path    **参数解释：**
    需要被更新的标签唯一标识符（ID）。
    **约束限制：**
    字符串长度为0到100。
    **取值范围：**
    0-100字符。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    对该标签用途或修改变动的详细说明。
    **约束限制：**
    字符串长度为0到400个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --enums.[N].color
    optional    string    body    **参数解释：**
    标签项展示颜色。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~1000。
    **默认取值：**
    不涉及。
  --enums.[N].id
    optional    string    body    **参数解释：**
    标签值的唯一标识符（ID）。
    **约束限制：**
    字符串长度0-100。
    **取值范围：**
    字符长度0-100。
    **默认值：**
    不涉及
  --enums.[N].order
    optional    integer    body    **参数解释：**
    标签项排序序号，数值越小展示越靠前（按升序排列）。
    **约束限制：**
    可选，非负整数。
    **取值范围：**
    0~10000。
    **默认取值：**
    0（不传时默认为0，按添加顺序展示）。
  --enums.[N].status
    optional    string    body    **参数解释：**
    标签项状态。
    **约束限制：**
    可选，必须为枚举值之一。
    **取值范围：**
    - ACTIVE：启用
    - INACTIVE：停用
    **默认取值：**
    ACTIVE（不传默认为启用）。
  --enums.[N].tag_value_name
    optional    string    body    **参数解释：**
    标签面向用户展示的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    optional    string    body    **参数解释：**
    更新后的标签名称。
    **约束限制：**
    字符串长度为0到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateOpsLabel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsLabel --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "enums": [
      {
        "color": "value",
        "id": "value",
        "order": 1,
        "status": "value",
        "tag_value_name": "value"
      }
    ],
    "name": "value"
  },
  "path": {
    "label_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateOpsLabel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    标签的唯一标识符（ID）。
    **约束限制：**
    字符串长度为1到64个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  name
    string    **参数解释：**
    更新后的标签名称。
    **取值范围：**
    不涉及。
  type
    string    **参数解释：**
    标签的类型（如free-text等）。
    **取值范围：**
    不涉及。
  description
    string    **参数解释：**
    标签的详细描述信息。
    **取值范围：**
    不涉及。
  enums.[N].id
    string    **参数解释：**
    标签值的唯一标识符（ID）。
    **约束限制：**
    字符串长度0-100。
    **取值范围：**
    字符长度0-100。
    **默认值：**
    不涉及
  enums.[N].tag_value_name
    string    **参数解释：**
    标签面向用户展示的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  enums.[N].status
    string    **参数解释：**
    标签项状态。
    **约束限制：**
    可选，必须为枚举值之一。
    **取值范围：**
    - ACTIVE：启用
    - INACTIVE：停用
    **默认取值：**
    ACTIVE（不传默认为启用）。
  enums.[N].color
    string    **参数解释：**
    标签项展示颜色。
    **约束限制：**
    不涉及。
    **取值范围：**
    0~1000。
    **默认取值：**
    不涉及。
  enums.[N].order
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
  "description": "暂无描述",
  "enums": [
    {
      "display_name": "test",
      "id": "bff361a2-8b57-46cc-8259-faba0dae34e4"
    }
  ],
  "id": "bff361a2-8b57-46cc-8259-faba0dae34e4",
  "name": "分类标签",
  "type": "free-text"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
