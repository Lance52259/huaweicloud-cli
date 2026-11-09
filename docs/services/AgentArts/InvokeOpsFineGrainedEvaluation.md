# InvokeOpsFineGrainedEvaluation

该接口提供细粒度评估能力，基于评估器维度，无需预先创建评测集和评估任务，只需指定评估器并传入待评估数据即可完成评估，评估结果通过流式（SSE）或非流式方式返回。

适用场景：
- 场景1（dataset）：对已有的输入输出数据进行评估评分。
- 场景2（agent）：传入输入调用智能体获取输出后进行评估。
- 场景3（trace）：传入TraceId，从可观测子服务获取trace数据后进行评估。

与现有评估任务流程的区别：
- 无需创建评测集，数据直接在请求中传入。
- 无需创建评估任务，即发即评。
- 评估结果默认不持久化，仅在响应中返回。
- 支持SSE流式返回，评估过程中实时推送结果。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluators/{{evaluator_id}}/evaluations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --evaluator_id
    required    string    path    **参数解释：**
    评估器的唯一标识符，用于指定本次评估使用的评估器。
    **约束限制：**
    字符串类型，长度1到36字符，评估器必须已存在。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
    **默认取值：**
    不涉及。
  --evaluator_version
    required    string    body    **参数解释：**
    评估器的版本号，用于指定使用评估器的特定版本。
    **约束限制：**
    字符串类型，最大长度36。
    **取值范围：**
    系统内有效的评估器版本号。
    **默认取值：**
    评估器最新版本。
  --scenario
    required    string    body    **参数解释：**
    评估场景，指定本次评估的数据来源和处理方式。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    - dataset：评测集评估，直接传入输入输出数据进行评估。
    - agent：智能体调用评估，传入输入调用智能体获取输出后进行评估。
    - trace：Trace评估，传入TraceId从可观测子服务获取trace数据后进行评估。
    **默认取值：**
    不涉及。
  --data.agent_output_variable
    optional    string    body    **参数解释：**
    评估器中接收智能体输出的变量名，scenario=agent时使用。API调用智能体获取输出后，将输出填入该变量名对应的字段中。若不传，默认为actual_output。
    **约束限制：**
    字符长度1到100。
    **取值范围：**
    评估器Prompt模板中定义的变量名。
    **默认取值：**
    actual_output。
  --data.evaluation_object_config.id
    optional    string    body    **参数解释：**
    评估对象的唯一标识符。
    **约束限制：**
    字符长度1到36。
    **取值范围：**
    符合通用唯一识别码(UUID)标准的字符串。
    **默认取值：**
    不涉及。
  --data.evaluation_object_config.inputs_mapping.input
    optional    string    body    **参数解释：**
    智能体执行时的输入参数来源字段。
    **约束限制：**
    字符长度1到100。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.evaluation_object_config.inputs_mapping.workflow_input.query
    optional    string    body    **参数解释：**
    工作流执行时的参数来源。
    **约束限制：**
    字符长度1到100。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.evaluation_object_config.name
    optional    string    body    **参数解释：**
    评估对象的名称。
    **约束限制：**
    字符长度1到100。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.evaluation_object_config.type
    optional    string    body    **参数解释：**
    评估对象的类型。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    WORKFLOW, AGENT, MULTI_AGENT。
    **默认取值：**
    不涉及。
  --data.evaluation_object_config.version
    optional    string    body    **参数解释：**
    评估对象的版本号。
    **约束限制：**
    字符长度1到100。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.items.[N].[N].key
    optional    string    body    **参数解释：**
    字段名，与评估器Prompt模板中的变量名对应。
    **约束限制：**
    字符长度1到100，同一item内不允许重复。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.items.[N].[N].value
    optional    string    body    **参数解释：**
    字段值。
    **约束限制：**
    字符长度0到10000。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --data.trace_ids.[N]
    optional    array<string>    body    **参数解释：**
    待评估的TraceId列表，API将根据TraceId从可观测子服务获取对应的trace数据后进行评估，scenario=trace时必填。
    **约束限制：**
    数组长度1到100，每个元素字符长度1到100。TraceId必须在可观测子服务中存在，否则返回TRACE_NOT_FOUND错误。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --stream
    optional    boolean    body    **参数解释：**
    是否启用流式返回。启用后，评估结果通过SSE（Server-Sent Events）协议逐步推送，调用方可实时获取评估进度和结果。
    **约束限制：**
    不涉及。
    **取值范围：**
    true（流式返回）、false（非流式返回，等待全部评估完成后一次性返回JSON结果）。
    **默认取值：**
    true。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts InvokeOpsFineGrainedEvaluation --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts InvokeOpsFineGrainedEvaluation --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "data": {
      "agent_output_variable": "actual_output",
      "evaluation_object_config": {
        "id": "5d61ce56-ae88-4dbd-85e7-07a6b1f38b46",
        "inputs_mapping": {
          "input": "instruction",
          "workflow_input": {
            "query": "instruction"
          }
        },
        "name": "my-agent",
        "type": "AGENT",
        "version": "1772677877865"
      },
      "items": [
        {
          "key": "input",
          "value": "请介绍一下量子计算的基本原理"
        }
      ],
      "trace_ids": [
        {}
      ]
    },
    "evaluator_version": "1.0.0",
    "scenario": "dataset",
    "stream": true
  },
  "path": {
    "evaluator_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts InvokeOpsFineGrainedEvaluation --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  data.items.[N].index
    integer    **参数解释：**
    数据条目的索引，从0开始。
    **取值范围：**
    不涉及。
  data.items.[N].item_id
    string    **参数解释：**
    数据条目的标识。scenario=dataset和scenario=agent时为item_N格式，scenario=trace时为对应的trace_id。
    **取值范围：**
    不涉及。
  data.items.[N].status_code
    string    **参数解释：**
    单条数据评估执行的状态码。"0"表示评估成功，非"0"表示评估过程中出现异常。
    **取值范围：**
    "0"（评估成功）、非"0"（评估异常，如"1"等）。
  data.items.[N].error
    string    **参数解释：**
    评估过程中产生的错误详细信息。仅在status_code非"0"时出现。
    **取值范围：**
    描述性错误字符串。
  data.items.[N].score
    number    **参数解释：**
    评估评分，取值范围0到1。
    **取值范围：**
    0 - 1。
  data.items.[N].reason
    string    **参数解释：**
    评估原因说明。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "items": [
      {
        "index": 0,
        "item_id": "item_0",
        "reason": "回答准确，逻辑清晰",
        "score": 0.85,
        "status_code": "0"
      },
      {
        "index": 1,
        "item_id": "item_1",
        "reason": "回答基本正确，但存在遗漏",
        "score": 0.78,
        "status_code": "0"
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
### 错误响应示例（HTTP 403）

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
### 错误响应示例（HTTP 404）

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
### 错误响应示例（HTTP 429）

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
### 错误响应示例（HTTP 500）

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
