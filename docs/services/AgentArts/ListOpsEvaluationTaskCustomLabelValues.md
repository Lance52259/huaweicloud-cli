# ListOpsEvaluationTaskCustomLabelValues

该接口用于查询评估任务的自定义标签值，支持按标签ID和项目ID进行过滤查询，适用于标签数据查询和分析的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/custom-labels-values`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该ID用于在API路径中精确定位需要操作的目标任务。
    **约束限制：**
    长度为0到100个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --item_id
    optional    string    query    **参数解释：**
    评测集条目的唯一标识符（ID）。
    **约束限制：**
    长度为1到1000个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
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
  --tag_id
    optional    string    query    **参数解释：**
    标签的唯一标识符（ID）。
    **约束限制：**
    字符串长度为1到100个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsEvaluationTaskCustomLabelValues --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsEvaluationTaskCustomLabelValues --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "task_id": "value"
  },
  "query": {
    "item_id": "value",
    "limit": 1,
    "offset": 1,
    "tag_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsEvaluationTaskCustomLabelValues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    **参数解释：**
    提示信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 query succeed。
    **默认取值：**
    不涉及。
  code
    integer    **参数解释：**
    业务状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    固定为 200。
    **默认取值：**
    不涉及。
  data.[N].id
    string    **参数解释：**
    记录唯一标识（MongoDB ObjectId）。
    **约束限制：**
    不涉及。
    **取值范围：**
    24位十六进制字符串。
    **默认取值：**
    不涉及。
  data.[N].task_id
    string    **参数解释：**
    任务ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].account_id
    string    **参数解释：**
    租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].tag_id
    string    **参数解释：**
    标签ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].tag_type
    string    **参数解释：**
    标签类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].item_id
    string    **参数解释：**
    数据集条目ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].annotated_value
    string    **参数解释：**
    标注值（实际记录的标签值内容）。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  data.[N].create_at
    string    **参数解释：**
    创建时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    ISO 8601 时间格式。
    **默认取值：**
    不涉及。
  data.[N].update_at
    string    **参数解释：**
    更新时间。
    **约束限制：**
    不涉及。
    **取值范围：**
    ISO 8601 时间格式。
    **默认取值：**
    不涉及。
  data.[N].is_delete
    boolean    **参数解释：**
    是否已删除标记。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true：已删除
    - false：未删除
    **默认取值：**
    不涉及。
  total
    integer    **参数解释：**
    满足查询条件的记录总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "data": [
      {
        "account_id": "6c23f0482eb54863ba41cc42dab176dc",
        "annotated_value": "52",
        "created_at": "2026-04-14T01:22:42.192Z",
        "id": "69dd96e28d71a0ed771dca86",
        "is_delete": false,
        "item_id": "69dc48fe683ed580dd4641c6",
        "tag_id": "639a0c3e-28ce-4949-9614-71e46e790ea3",
        "tag_type": "free_text",
        "task_id": "31f26847-58c0-4966-b3b4-2141d217f433",
        "updated_at": "2026-04-14T01:22:42.192Z"
      },
      {
        "account_id": "6c23f0482eb54863ba41cc42dab176dc",
        "annotated_value": "52",
        "created_at": "2026-04-14T01:22:42.192Z",
        "id": "69dd96e28d71a0ed771dca87",
        "is_delete": false,
        "item_id": "69dc48fe683ed580dd4641c4",
        "tag_id": "639a0c3e-28ce-4949-9614-71e46e790ea3",
        "tag_type": "free_text",
        "task_id": "31f26847-58c0-4966-b3b4-2141d217f433",
        "updated_at": "2026-04-14T01:22:42.192Z"
      }
    ],
    "msg": "query succeed",
    "total": 10
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
