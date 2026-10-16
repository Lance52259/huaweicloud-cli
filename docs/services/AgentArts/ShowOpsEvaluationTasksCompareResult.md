# ShowOpsEvaluationTasksCompareResult

该接口用于统计不同评估任务的对比结果，包含每个任务在每个评估器的得分情况、每个评估器得分、任务状态、任务耗时、任务消耗总token，适用于数据特征分析和评估任务管理的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-tasks/{{task_id}}/result-comparisons`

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
```

## 请求示例

1. 执行 `hcloud AgentArts ShowOpsEvaluationTasksCompareResult --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ShowOpsEvaluationTasksCompareResult --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "task_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "task_ids": "value"
  }
}
```

```bash
hcloud AgentArts ShowOpsEvaluationTasksCompareResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.[N].benchmark_group.[N].item_id
    string    测试项的唯一标识符（ObjectId格式）。
  data.[N].benchmark_group.[N].item_data.[N].user_input
    string    用户输入的文本内容。
  data.[N].benchmark_group.[N].item_data.[N].user_output
    string    系统或模型针对该输入给出的输出内容。
  data.[N].benchmark_group.[N].dataset_id
    string    测试所用数据集的唯一标识符（UUID格式）。
  data.[N].benchmark_group.[N].dataset_version
    string    数据集的版本标识符（UUID格式）。
  data.[N].benchmark_group.[N].evaluations.[N].evaluator_id
    string    评估器的唯一标识符，如TaskCompletion、TurnRelevancy等。
  data.[N].benchmark_group.[N].evaluations.[N].evaluator_version
    string    评估器的版本号，如“1.0.0”。
  data.[N].benchmark_group.[N].evaluations.[N].score
    number    评估得分，通常在0到1之间；若评估失败，该值可能为0。
  data.[N].benchmark_group.[N].evaluations.[N].reason
    string    评估得分的详细理由文本，失败时可为空字符串。
  data.[N].benchmark_group.[N].evaluations.[N].latency_s
    integer    评估器执行的耗时，单位为秒。
  data.[N].benchmark_group.[N].evaluations.[N].status_code
    string    评估执行状态：SUCCESS表示成功，FAILED表示失败（如超时、网络错误等）。
  data.[N].benchmark_group.[N].evaluations.[N].error
    string    失败时的详细错误信息；成功时为空字符串。
  data.[N].benchmark_group.[N].evaluations.[N].input_token_usage
    integer    评估器处理输入时消耗的 token 数量。
  data.[N].benchmark_group.[N].evaluations.[N].output_token_usage
    integer    评估器生成输出时消耗的 token 数量。
  data.[N].benchmark_group.[N].evaluations.[N].correction.{*}.reason
    string    纠正原因。
  data.[N].benchmark_group.[N].evaluations.[N].correction.{*}.score
    number    纠正后的得分，通常在0到1之间。
  data.[N].benchmark_group.[N].evaluations.[N].correction.{*}.updated_user_id
    string    纠正者的用户ID。
  data.[N].benchmark_group.[N].evaluations.[N].retry_count
    integer    评估器失败后重试的次数。
  data.[N].benchmark_group.[N].evaluations.[N].created_at
    string    评估记录创建时间，ISO 8601格式（UTC）。
  data.[N].benchmark_group.[N].evaluations.[N].evaluator_name
    string    评估器的人类可读名称，如“任务完成度”、“相关性”。
  data.[N].benchmark_group.[N].task_name
    string    测试任务的名称，如“正确性评估-正式测试xxxxx”。
  data.[N].benchmark_group.[N].task_id
    string    测试任务的唯一标识符（UUID 格式）。
  data.[N].control_group.[N].item_id
    string    测试项的唯一标识符（ObjectId格式）。
  data.[N].control_group.[N].item_data.[N].user_input
    string    用户输入的文本内容。
  data.[N].control_group.[N].item_data.[N].user_output
    string    系统或模型针对该输入给出的输出内容。
  data.[N].control_group.[N].dataset_id
    string    测试所用数据集的唯一标识符（UUID格式）。
  data.[N].control_group.[N].dataset_version
    string    数据集的版本标识符（UUID格式）。
  data.[N].control_group.[N].evaluations.[N].evaluator_id
    string    评估器的唯一标识符，如TaskCompletion、TurnRelevancy等。
  data.[N].control_group.[N].evaluations.[N].evaluator_version
    string    评估器的版本号，如“1.0.0”。
  data.[N].control_group.[N].evaluations.[N].score
    number    评估得分，通常在0到1之间；若评估失败，该值可能为0。
  data.[N].control_group.[N].evaluations.[N].reason
    string    评估得分的详细理由文本，失败时可为空字符串。
  data.[N].control_group.[N].evaluations.[N].latency_s
    integer    评估器执行的耗时，单位为秒。
  data.[N].control_group.[N].evaluations.[N].status_code
    string    评估执行状态：SUCCESS表示成功，FAILED表示失败（如超时、网络错误等）。
  data.[N].control_group.[N].evaluations.[N].error
    string    失败时的详细错误信息；成功时为空字符串。
  data.[N].control_group.[N].evaluations.[N].input_token_usage
    integer    评估器处理输入时消耗的 token 数量。
  data.[N].control_group.[N].evaluations.[N].output_token_usage
    integer    评估器生成输出时消耗的 token 数量。
  data.[N].control_group.[N].evaluations.[N].correction.{*}.reason
    string    纠正原因。
  data.[N].control_group.[N].evaluations.[N].correction.{*}.score
    number    纠正后的得分，通常在0到1之间。
  data.[N].control_group.[N].evaluations.[N].correction.{*}.updated_user_id
    string    纠正者的用户ID。
  data.[N].control_group.[N].evaluations.[N].retry_count
    integer    评估器失败后重试的次数。
  data.[N].control_group.[N].evaluations.[N].created_at
    string    评估记录创建时间，ISO 8601格式（UTC）。
  data.[N].control_group.[N].evaluations.[N].evaluator_name
    string    评估器的人类可读名称，如“任务完成度”、“相关性”。
  data.[N].control_group.[N].task_name
    string    测试任务的名称，如“正确性评估-正式测试xxxxx”。
  data.[N].control_group.[N].task_id
    string    测试任务的唯一标识符（UUID 格式）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": [
    {
      "benchmark_group": [
        {
          "dataset_id": "c5784498-75a4-4a39-9a88-d34c96c5ac23",
          "dataset_version": "410eef1f-292c-41e9-9d92-cfd54c202954",
          "evaluations": [
            {
              "created_at": "2026-03-31T06:54:09.974Z",
              "error": "评估失败。【[ERR_INVALID_TYPE(1002)] Metric 'TaskCompletionMetric' is not a valid metric for a multi-turn TestCase. (Hint: Use a metric that inherits from BaseSessionMetric for TestCases with multiple turns.)】",
              "evaluator_id": "TaskCompletion",
              "evaluator_name": "任务完成度",
              "evaluator_version": "1.0.0",
              "input_token_usage": 20,
              "latency_s": 8,
              "output_token_usage": 3,
              "reason": "",
              "retry_count": 4,
              "score": 0,
              "status_code": "FAILED"
            },
            {
              "created_at": "2026-03-31T06:54:09.974Z",
              "error": "",
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "evaluator_version": "1.0.0",
              "input_token_usage": 1864,
              "latency_s": 6,
              "output_token_usage": 92,
              "reason": "得分为 1.0，因为不相关性描述列表为空，表明AI回复的消息'actual_output'与用户的消息'input'之间没有任何不相关之处，完全符合对话上下文和用户需求。",
              "retry_count": 1,
              "score": 1,
              "status_code": "SUCCESS"
            }
          ],
          "item_data": [
            {
              "user_input": "2-1",
              "user_output": "2-1"
            },
            {
              "user_input": "2-2",
              "user_output": "2-2"
            }
          ],
          "item_id": "69cb54fa4ff1d28db99b80f9",
          "task_id": "a9bc0aa7-f93c-464d-945b-b7dd3b52945a",
          "task_name": "正确性评估-正式测试3544585"
        }
      ],
      "control_group": [
        {
          "dataset_id": "c5784498-75a4-4a39-9a88-d34c96c5ac23",
          "dataset_version": "410eef1f-292c-41e9-9d92-cfd54c202954",
          "evaluations": [
            {
              "created_at": "2026-03-31T05:03:01.736Z",
              "error": "",
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "evaluator_version": "1.0.0",
              "input_token_usage": 1864,
              "latency_s": 6,
              "output_token_usage": 79,
              "reason": "得分为 1.0，因为不相关性描述列表为空，表明AI回复的消息与用户的消息完全相关，没有任何不相关之处。",
              "retry_count": 1,
              "score": 1,
              "status_code": "SUCCESS"
            }
          ],
          "item_data": [
            {
              "user_input": "2-1",
              "user_output": "2-1"
            },
            {
              "user_input": "2-2",
              "user_output": "2-2"
            }
          ],
          "item_id": "69cb54fa4ff1d28db99b80f9",
          "task_id": "ca1ca597-e3ea-4a0b-9e4b-e1967630eef0",
          "task_name": "正确性评估-正式测试358585"
        },
        {
          "dataset_id": "710916e2-4969-44dd-9e79-0461b1f0472f",
          "dataset_version": "a42aa06a-5309-4967-9a22-fae2cb9a6238",
          "evaluations": [
            {
              "created_at": "2026-03-31T04:45:55.052Z",
              "error": "评估失败。【{'code': 5004, 'name': 'ERR_LLM_TIMEOUT', 'message': 'LLM network timeout or connection error: Connection error.', 'suggestion': 'Check your network connectivity or try running the evaluation later.', 'details': {'error_type': 'APIConnectionError'}}】",
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "evaluator_version": "1.0.0",
              "input_token_usage": 0,
              "latency_s": 4,
              "output_token_usage": 0,
              "reason": "",
              "retry_count": 4,
              "score": 0,
              "status_code": "FAILED"
            }
          ],
          "item_data": [
            {
              "user_input": "1",
              "user_output": "测试33333"
            },
            {
              "user_input": "1",
              "user_output": "测试33333"
            }
          ],
          "item_id": "69ca264687cc01c224371c78",
          "task_id": "73922be4-f10b-414b-94fa-f0c802e04b78",
          "task_name": "正确性评估-正式测试38995"
        }
      ]
    },
    {
      "benchmark_group": [
        {
          "dataset_id": "c5784498-75a4-4a39-9a88-d34c96c5ac23",
          "dataset_version": "410eef1f-292c-41e9-9d92-cfd54c202954",
          "evaluations": [
            {
              "created_at": "2026-03-31T06:54:09.974Z",
              "error": "评估失败。【[ERR_INVALID_TYPE(1002)] Metric 'TaskCompletionMetric' is not a valid metric for a multi-turn TestCase. (Hint: Use a metric that inherits from BaseSessionMetric for TestCases with multiple turns.)】",
              "evaluator_id": "TaskCompletion",
              "evaluator_name": "任务完成度",
              "evaluator_version": "1.0.0",
              "input_token_usage": 2,
              "latency_s": 1,
              "output_token_usage": 1,
              "reason": "",
              "retry_count": 4,
              "score": 0,
              "status_code": "FAILED"
            },
            {
              "created_at": "2026-03-31T06:54:09.974Z",
              "error": "",
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "evaluator_version": "1.0.0",
              "input_token_usage": 1864,
              "latency_s": 5,
              "output_token_usage": 79,
              "reason": "得分为 1.0，因为不相关性描述列表为空，表明AI回复的消息与用户的消息完全相关，没有任何不相关之处。",
              "retry_count": 1,
              "score": 1,
              "status_code": "SUCCESS"
            }
          ],
          "item_data": [
            {
              "user_input": "1-1",
              "user_output": "1-2"
            },
            {
              "user_input": "1-2",
              "user_output": "1-2"
            }
          ],
          "item_id": "69cb54fa4ff1d28db99b80f8",
          "task_id": "a9bc0aa7-f93c-464d-945b-b7dd3b52945a",
          "task_name": "正确性评估-正式测试3544585"
        }
      ],
      "control_group": [
        {
          "dataset_id": "c5784498-75a4-4a39-9a88-d34c96c5ac23",
          "dataset_version": "410eef1f-292c-41e9-9d92-cfd54c202954",
          "evaluations": [
            {
              "created_at": "2026-03-31T05:03:01.736Z",
              "error": "",
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "evaluator_version": "1.0.0",
              "input_token_usage": 1864,
              "latency_s": 5,
              "output_token_usage": 76,
              "reason": "得分为 1.0，因为不相关性描述列表为空，表明AI回复的消息与用户的消息完全相关，没有任何不相关之处。",
              "retry_count": 1,
              "score": 1,
              "status_code": "SUCCESS"
            }
          ],
          "item_data": [
            {
              "user_input": "1-1",
              "user_output": "1-2"
            },
            {
              "user_input": "1-2",
              "user_output": "1-2"
            }
          ],
          "item_id": "69cb54fa4ff1d28db99b80f8",
          "task_id": "ca1ca597-e3ea-4a0b-9e4b-e1967630eef0",
          "task_name": "正确性评估-正式测试358585"
        },
        {
          "dataset_id": "710916e2-4969-44dd-9e79-0461b1f0472f",
          "dataset_version": "a42aa06a-5309-4967-9a22-fae2cb9a6238",
          "evaluations": [
            {
              "created_at": "2026-03-31T04:45:55.052Z",
              "error": "评估失败。【{'code': 5004, 'name': 'ERR_LLM_TIMEOUT', 'message': 'LLM network timeout or connection error: Connection error.', 'suggestion': 'Check your network connectivity or try running the evaluation later.', 'details': {'error_type': 'APIConnectionError'}}】",
              "evaluator_id": "TurnRelevancy",
              "evaluator_name": "相关性",
              "evaluator_version": "1.0.0",
              "input_token_usage": 0,
              "latency_s": 4,
              "output_token_usage": 0,
              "reason": "",
              "retry_count": 4,
              "score": 0,
              "status_code": "FAILED"
            }
          ],
          "item_data": [
            {
              "user_input": "1",
              "user_output": "测试33333"
            },
            {
              "user_input": "1",
              "user_output": "测试33333"
            }
          ],
          "item_id": "69c9ef8fd642c4aacc40ab98",
          "task_id": "73922be4-f10b-414b-94fa-f0c802e04b78",
          "task_name": "正确性评估-正式测试38995"
        }
      ]
    }
  ],
  "total": 10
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
