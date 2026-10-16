# ShowOpsEvaluationTask

该接口用于获取评估任务的详细信息，包括任务配置、状态、统计结果等完整信息，适用于任务详情查看的场景。
适用场景：
- 查看评估任务的完整配置和执行状态。
- 分析任务运行过程中的性能和结果统计信息。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    评估任务的唯一标识符（ID）。该参数嵌入在API路径中，用于定位需要操作的具体任务实例。
    **约束限制：**
    长度为0到100个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --name
    optional    string    query    **参数解释：**
    评估任务的名称。作为查询参数使用时，可根据任务名称进行精确或过滤匹配。
    **约束限制：**
    长度为0到120个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTask --cli-profile=profileName --task_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.task.id
    string    评估任务的唯一标识符。
  data.task.name
    string    评估任务名称。
  data.task.description
    string    评估任务描述。
  data.task.eval_mode
    string    评估模式（OFFLINE/ONLINE）。
  data.task.status
    string    任务状态（PENDING/RUNNING/COMPLETED/STOPPED等）。
  data.task.dataset_id
    string    关联的评测集ID。
  data.task.dataset_name
    string    关联的评测集名称。
  data.task.input_source_type
    string    输入源类型（DATASET_STATIC/DATASET_DYNAMIC/TRACE_STREAM）。
  data.task.created_at
    string    创建时间。
  data.task.updated_at
    string    更新时间。
  data.task.tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  data.task.tags.[N].value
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
  data.fuzz_name.[N]
    array<string>    同名任务列表（通过 name 参数模糊查询时的同名任务名称）。
  data.usage.task_id
    string    任务ID
  data.usage.prompt_tokens
    integer    输入 Token 数
  data.usage.completion_tokens
    integer    输出 Token 数
  data.usage.total_tokens
    integer    总 Token 数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "items": [
      {
        "id": "1769499746650415700514"
      }
    ],
    "total": 3
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
