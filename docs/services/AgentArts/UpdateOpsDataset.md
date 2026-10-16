# UpdateOpsDataset

该接口用于更新现有评测集的名称和业务描述等信息，旨在确保资产信息的准确性与时效性，且操作不涉及对Schema字段定义的变更。
适用场景：
- 描述完善：在评测集创建后，补充更详细的业务背景、用途说明或标注说明。
- 名称更改：根据业务需求变更或内部命名规范调整，修改评测集的显示名称。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/ops/datasets/{{dataset_id}}`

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
  --name
    required    string    body    **参数解释：**
    待更新的评测集显示名称。
    **约束限制：**
    必填参数；长度1到255字符。
    **取值范围：**
    中英文、数字、下划线（_）、中划线（-）等。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：**
    待更新的评测集用途或内容详细描述。
    **约束限制：**
    可选参数；长度0到200字符。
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
    不涉及。
    **取值范围：**
    由任意字符组成，长度为1~200个字符。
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
    不涉及。
    **取值范围：**
    - true：必填
    - false：可选
    **默认取值：**
    false。
  --schemas.[N].name
    optional    string    body    **参数解释：**
    评测集字段的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    由英文字母、数字和下划线组成，且以字母开头，长度为1~50个字符。
    **默认取值：**
    不涉及。
  --schemas.[N].type
    optional    string    body    **参数解释：**
    字段的数据存储与校验类型。
    **约束限制：**
    必填；必须在预定义的枚举值中选择。
    **取值范围：**
    - String：字符串类型
    - Integer：整数类型
    - Float：浮点数类型
    - Boolean：布尔值类型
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
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateOpsDataset --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateOpsDataset --skeleton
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
    ]
  },
  "path": {
    "dataset_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateOpsDataset --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  id
    string    **参数解释：**
    评测集的全局唯一标识符。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "ds_7590068991923321856"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
