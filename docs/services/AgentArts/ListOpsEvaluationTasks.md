# ListOpsEvaluationTasks

该接口用于获取评估任务列表信息，支持条件筛选和分页查询，返回任务的基本信息和执行状态，适用于任务管理和监控的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-tasks/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    required    integer    body    **参数解释：**
    指定每页返回的记录数量（页大小）。
    **约束限制：**
    1到100之间的整数。
    **取值范围：**
    1 到100。
    **默认取值：**
    10。
  --offset
    required    integer    body    **参数解释：**
    指定每次请求返回的偏移量，即从第几条数据开始查询。
    **约束限制：**
    1 到10000之间的整数。
    **取值范围：**
    1 到 10000。
    **默认取值：**
    1。
  --tag_key_exists.[N]
    optional    array<string>    body    **参数解释：**
    需要匹配的包含该标签名称的资源。
    **约束限制：**
    数组元素最小数量为0，最大数量为10，每个元素最大长度为128个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tag_key_matches.[N]
    optional    array<string>    body    **参数解释：**
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用。
    **约束限制：**
    tag_key_matches和tag_value_matches按索引位置配对。数组元素最小数量为0，最大数量为10，每个元素最大长度为128个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tag_match_policy
    optional    string    body    **参数解释：**
    标签匹配模式，仅针对tag_key_exists、tag_key_matches、tag_value_matches参数生效。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ALL：所有标签都必须匹配
    - ANY：任意一个标签匹配即可
    **默认取值：**
    ALL。
  --tag_value_matches.[N]
    optional    array<string>    body    **参数解释：**
    需要匹配的包含该标签值的资源，需要和tag_key_matches条件配合使用。
    **约束限制：**
    tag_key_matches和tag_value_matches按索引位置配对。数组元素最小数量为0，最大数量为10，每个元素最大长度为255个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsEvaluationTasks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsEvaluationTasks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "limit": 1,
    "offset": 1,
    "tag_key_exists": [
      {}
    ],
    "tag_key_matches": [
      {}
    ],
    "tag_match_policy": "value",
    "tag_value_matches": [
      {}
    ]
  }
}
```

```bash
hcloud AgentArts ListOpsEvaluationTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    符合条件的任务总数。
  data.items.[N].id
    string    评估任务的唯一标识符。
  data.items.[N].name
    string    评估任务名称。
  data.items.[N].description
    string    评估任务描述。
  data.items.[N].eval_mode
    string    评估模式（OFFLINE/ONLINE）。
  data.items.[N].status
    string    任务状态（PENDING/RUNNING/COMPLETED/STOPPED等）。
  data.items.[N].dataset_id
    string    关联的评测集ID。
  data.items.[N].dataset_name
    string    关联的评测集名称。
  data.items.[N].input_source_type
    string    输入源类型（DATASET_STATIC/DATASET_DYNAMIC/TRACE_STREAM）。
  data.items.[N].created_at
    string    创建时间。
  data.items.[N].updated_at
    string    更新时间。
  data.items.[N].tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  data.items.[N].tags.[N].value
    string    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
  data.avg_score.{*}
    string    各评估器的平均得分（键为评估器ID，值为平均得分字符串）。
  data.total_task_status.success
    integer    成功任务数
  data.total_task_status.partial_success
    integer    部分成功任务数
  data.total_task_status.running
    integer    运行中任务数
  data.total_task_status.pending
    integer    待执行任务数
  data.total_task_status.failed
    integer    失败任务数
  data.total_task_status.stopped
    integer    已停止任务数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "items": [
      {
        "created_at": "2026-01-27T15:42:26.650415+08:00",
        "dataset_name": "test1",
        "evaluation_object_type": "workflow",
        "id": "1769499746650415700514",
        "input_source_type": "DATASET_STATIC",
        "name": "hzx111asdf",
        "status": "PENDING"
      }
    ],
    "total": 3
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400003",
  "error_msg": "评估对象不存在"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
