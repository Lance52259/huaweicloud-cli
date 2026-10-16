# ListOpsEvaluationTaskResults

该接口用于获取评估任务的详细评估结果，包括各项评估指标的分数、用时和详细信息，适用于任务结果分析和质量评估的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluation-tasks/{{task_id}}/results`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    需要查询结果的评估任务唯一标识符（ID）。
    **约束限制：**
    字符串长度为0-100。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    required    integer    body    **参数解释：**
    指定单页返回的结果数量。
    **约束限制：**
    1到100之间的整数。
    **取值范围：**
    1到100。
    **默认取值：**
    10。
  --offset
    required    integer    body    **参数解释：**
    指定分页查询的起始偏移量。
    **约束限制：**
    1到10000之间的整数。
    **取值范围：**
    1到10000。
    **默认取值：**
    1。
  --filters
    optional    object    body    **参数解释：**
    任务过滤条件对象，支持模糊查询，用于精准筛选评估结果。
    **约束限制：**
    符合业务逻辑的JSON对象。
    **取值范围：**
    不涉及。
    **默认取值：**
    空对象。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsEvaluationTaskResults --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsEvaluationTaskResults --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filters": "value",
    "limit": 1,
    "offset": 1
  },
  "path": {
    "task_id": "value"
  }
}
```

```bash
hcloud AgentArts ListOpsEvaluationTaskResults --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.total
    integer    **参数解释：**
    满足查询条件的评估结果总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
  data.items.[N].item_id
    string    数据条目ID。
  data.items.[N].session_id
    string    会话ID。
  data.items.[N].dataset_id
    string    数据集ID。
  data.items.[N].dataset_version
    string    数据集版本。
  data.items.[N].dataset_name
    string    数据集名称。
  data.items.[N].task_id
    string    任务ID。
  data.items.[N].task_name
    string    任务名称。
  data.items.[N].item_data.[N]
    array<object>    数据条目原始数据。
  data.items.[N].agent_output.[N]
    array<string>    智能体输出列表。
  data.items.[N].trace_ids.[N]
    array<string>    轨迹ID列表。
  data.items.[N].evaluations.[N].evaluator_id
    string    评估器ID。
  data.items.[N].evaluations.[N].evaluator_version
    string    评估器版本。
  data.items.[N].evaluations.[N].evaluator_name
    string    评估器名称。
  data.items.[N].evaluations.[N].score
    number    评估得分。
  data.items.[N].evaluations.[N].reason
    string    评估理由。
  data.items.[N].evaluations.[N].latency_s
    integer    评估耗时（秒）。
  data.items.[N].evaluations.[N].status_code
    string    评估状态码。
  data.items.[N].evaluations.[N].error
    string    错误信息。
  data.items.[N].evaluations.[N].retry_count
    integer    重试次数。
  data.items.[N].evaluations.[N].created_at
    string    评估时间。
  data.items.[N].evaluations.[N].correction
    object    人工校正信息。
  data.items.[N].annotations.[N]
    array<object>    人工标注列表。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "items": [
      {
        "dataset_name": "dataset_name",
        "evaluations": [
          {
            "latency_s": 20,
            "reason": "回答完全正确",
            "score": 0.8
          }
        ],
        "item_id": "item-f80ce759-490a-4472-b779-80dc5e564f5b"
      }
    ],
    "total": 1
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
