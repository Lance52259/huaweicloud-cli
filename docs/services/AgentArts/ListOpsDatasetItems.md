# ListOpsDatasetItems

该接口用于分页检索指定评测集的具体数据记录，支持查看当前草稿态数据或特定历史发布版本的数据样本。
适用场景：
- 内容预览：在评测集详情页分页展示具体的数据行，供用户直观核查数据质量。
- 版本溯源：通过指定版本ID，检索并对比历史发布版本中的样本数据。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/datasets/{{dataset_id}}/items`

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
  --limit
    optional    integer    query    **参数解释：**
    单次查询返回的最大记录数量。用于控制分页查询时每页显示的数据条数。
    **约束限制：**
    必须为整数，且大小在1到100之间。
    **取值范围：**
    1-100。
    **默认取值：**
    10。
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与 limit参数配合实现分页功能。
    **约束限制：**
    必须为整数，且大小在0到10,000之间。
    **取值范围：**
    0-10000。
    **默认取值：**
    0。
  --version_id
    optional    string    query    **参数解释：**
    评测集的版本标识符（ID），用于指定查询特定历史版本下的数据条目。
    **约束限制：**
    字符串长度限制为0到100个字符。
    **取值范围：**
    有效的版本ID字符串。
    **默认取值：**
    若为空，默认指向当前的草稿版本（Draft）。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsDatasetItems --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsDatasetItems --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "dataset_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "version_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsDatasetItems --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  items.[N].id
    string    **参数解释：**
    数据条目的唯一标识符。
    **取值范围：**
    通常为符合 MongoDB ObjectID 规范的 24 位十六进制字符串。
  items.[N].turns.[N].turn_id
    string    **参数解释：**
    轮次的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  items.[N].turns.[N].fields.{*}.id
    string    **参数解释：**
    唯一标识。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
  items.[N].turns.[N].fields.{*}.key
    string    **参数解释：**
    字段名。
    **取值范围：**
    标准的字符串。
  items.[N].turns.[N].fields.{*}.type
    string    **参数解释：**
    字段的数据类型。
    **取值范围：**
    如 string, integer, float 等。
  items.[N].turns.[N].fields.{*}.content_type
    string    **参数解释：**
    内容展示类型。
    **取值范围：**
    如 text, markdown, image 等。
  items.[N].turns.[N].fields.{*}.value
    object    **参数解释：**
    字段承载的实际业务数据。
    **取值范围：**
    根据type字段确定具体数据类型和格式。
  items.[N].turns.[N].fields.{*}.required
    boolean    **参数解释：**
    字段是否必填。
    **取值范围：**
    布尔值，true或者false。
  items.[N].created_at
    string    **参数解释：**
    该条目被首次创建的时间。
    **取值范围：**
    UTC 时间字符串。
  items.[N].updated_at
    string    **参数解释：**
    该条目最后一次被修改的时间。
    **取值范围：**
    UTC 时间字符串。
  total
    integer    **参数解释：**
    评测集中满足查询条件的记录总数。
    **取值范围：**
    0到2147483647。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
    {
      "created_at": "2026-04-12T10:16:48Z",
      "id": "69db711057456f5c7d422aa9",
      "turns": [
        {
          "fields": {
            "input": {
              "content_type": "text",
              "id": "id",
              "key": "key",
              "require": false,
              "type": "String",
              "value": "中国首都是哪里"
            },
            "reference_output": {
              "content_type": "text",
              "id": "id",
              "key": "key",
              "require": false,
              "type": "String",
              "value": "北京"
            }
          }
        }
      ],
      "updated_at": "2026-04-12T10:16:48Z"
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
