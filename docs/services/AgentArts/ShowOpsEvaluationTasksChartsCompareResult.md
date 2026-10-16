# ShowOpsEvaluationTasksChartsCompareResult

该接口用于统计不同评估任务的对比结果报告，包含评估器得分情况、得分概览、任务消耗总token统计，适用于数据特征分析和评估任务管理的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/statistic-comparisons`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --task_id
    required    string    path    **参数解释：**
    基线评估任务的唯一标识符（ID）。
    **约束限制：**
    字符长度在0到100之间。
    **取值范围：**
    长度为0到100个字符的字符串。
    **默认取值：**
    不涉及。
  --task_ids
    required    string    query    **参数解释：**
    基线评估任务的唯一标识符列表，多个任务间用逗号相隔。
    **约束限制：**
    字符串类型，最大长度1000字符。
    **取值范围：**
    字符串长度不超过1000。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationTasksChartsCompareResult --cli-profile=profileName --task_id=value --task_ids=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.task_metrics_stats.[N].task_id
    string    任务的唯一标识符（UUID格式）。
  data.task_metrics_stats.[N].ave_score
    number    所有评估器得分的平均值（跨评估器、跨样本）。
  data.task_metrics_stats.[N].ave_latency_s
    integer    所有评估的平均延迟（秒）。
  data.task_metrics_stats.[N].ave_input_token
    integer    所有评估的平均输入token数。
  data.task_metrics_stats.[N].ave_output_token
    integer    所有评估的平均输出token数。
  data.task_metrics_stats.[N].ave_total_token
    integer    所有评估的平均总token数（输入+输出）。
  data.task_metrics_stats.[N].max_score
    number    所有评估的最大得分。
  data.task_metrics_stats.[N].max_latency_s
    integer    所有评估的最大延迟（秒）。
  data.task_metrics_stats.[N].max_input_token
    integer    所有评估的最大输入token数。
  data.task_metrics_stats.[N].max_output_token
    integer    所有评估的最大输出token数。
  data.task_metrics_stats.[N].max_total_token
    integer    所有评估的最大总token数。
  data.task_metrics_stats.[N].min_score
    number    所有评估的最小得分。
  data.task_metrics_stats.[N].min_latency_s
    integer    所有评估的最小延迟（秒）。
  data.task_metrics_stats.[N].min_input_token
    integer    所有评估的最小输入token数。
  data.task_metrics_stats.[N].min_output_token
    integer    所有评估的最小输出token数。
  data.task_metrics_stats.[N].min_total_token
    integer    所有评估的最小总token数。
  data.task_metrics_stats.[N].sum_score
    number    所有评估的得分总和。
  data.task_metrics_stats.[N].sum_latency_s
    integer    所有评估的延迟总和（秒）。
  data.task_metrics_stats.[N].sum_input_token
    integer    所有评估的输入token总和。
  data.task_metrics_stats.[N].sum_output_token
    integer    所有评估的输出token总和。
  data.task_metrics_stats.[N].sum_total_token
    integer    所有评估的总token总和。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].evaluator_id
    string    评估器的唯一标识符，如 TurnRelevancy、TaskCompletion。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].evaluator_name
    string    评估器的人类可读名称，如“相关性”、“任务完成度”。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].item_num
    integer    参与该评估器的样本数量（即评估次数）。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].avg_score
    number    该评估器的平均得分。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].max_score
    number    该评估器的最大得分。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].min_score
    number    该评估器的最小得分。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].sum_score
    number    该评估器的得分总和。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].ave_latency_s
    integer    该评估器的平均延迟（秒）。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].max_latency_s
    integer    该评估器的最大延迟（秒）。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].min_latency_s
    integer    该评估器的最小延迟（秒）。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].sum_latency_s
    integer    该评估器的延迟总和（秒）。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].ave_input_token
    integer    该评估器的平均输入token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].max_input_token
    integer    该评估器的最大输入token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].min_input_token
    integer    该评估器的最小输入token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].sum_input_token
    integer    该评估器的输入token总和。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].ave_output_token
    integer    该评估器的平均输出token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].max_output_token
    integer    该评估器的最大输出token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].min_output_token
    integer    该评估器的最小输出token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].sum_output_token
    integer    该评估器的输出token总和。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].ave_total_token
    integer    该评估器的平均总token数（输入+输出）。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].max_total_token
    integer    该评估器的最大总token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].min_total_token
    integer    该评估器的最小总token数。
  data.task_metrics_stats.[N].score_stats.evaluators.[N].sum_total_token
    integer    该评估器的总token总和。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "task_metrics_stats": [
      {
        "ave_input_token": 0,
        "ave_latency_s": 0,
        "ave_output_token": 0,
        "ave_score": 0.5,
        "ave_total_token": 0,
        "max_input_token": 0,
        "max_latency_s": 0,
        "max_output_token": 0,
        "max_total_token": 0,
        "min_input_token": 0,
        "min_latency_s": 0,
        "min_output_token": 0,
        "min_total_token": 0,
        "score_stats": {
          "evaluators": [
            {
              "ave_input_token": 0,
              "ave_latency_s": 0,
              "ave_output_token": 0,
              "ave_total_token": 0,
              "avg_score": 0,
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "item_num": 2,
              "max_input_token": 0,
              "max_latency_s": 0,
              "max_output_token": 0,
              "max_score": 0,
              "max_total_token": 0,
              "min_input_token": 0,
              "min_latency_s": 0,
              "min_output_token": 0,
              "min_score": 0,
              "min_total_token": 0,
              "sum_input_token": 0,
              "sum_latency_s": 0,
              "sum_output_token": 0,
              "sum_score": 0,
              "sum_total_token": 0
            },
            {
              "ave_input_token": 0,
              "ave_latency_s": 0,
              "ave_output_token": 0,
              "ave_total_token": 0,
              "avg_score": 1,
              "evaluator_id": "TaskCompletion",
              "evaluator_name": "任务完成度",
              "item_num": 2,
              "max_input_token": 0,
              "max_latency_s": 0,
              "max_output_token": 0,
              "max_score": 2,
              "max_total_token": 0,
              "min_input_token": 0,
              "min_latency_s": 0,
              "min_output_token": 0,
              "min_score": 0,
              "min_total_token": 0,
              "sum_input_token": 0,
              "sum_latency_s": 0,
              "sum_output_token": 0,
              "sum_score": 2,
              "sum_total_token": 0
            }
          ]
        },
        "sum_input_token": 0,
        "sum_latency_s": 0,
        "sum_output_token": 0,
        "sum_total_token": 0,
        "task_id": "bf05bc1b-c052-48e7-b267-792667b0bc4f"
      }
    ]
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
