# DebugOpsEvaluator

该接口用于对评估器的判分逻辑进行实时调试，通过输入样例数据验证评估器的解析能力、Prompt 效果及评分准确性。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluators/debug`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --evaluator_content_type
    optional    string    body    **参数解释：**
    评估器的内容类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - text：文本
    - trajectory：轨迹
    **默认取值：**
    不涉及。
  --evaluator_id
    optional    string    body    **参数解释：**
    待调试评估器的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。不传时表示纯调试模式，不关联已保存的评估器；传值时调试完成后可直接关联该评估器。
  --evaluator_version
    optional    string    body    **参数解释：**
    待调试评估器的版本号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。不传时使用该评估器的最新版本；传值时调试指定的评估器版本。
  --geval_config.criteria
    optional    string    body    **参数解释：**
    评估标准，描述大模型对输出进行评分的依据。
    **约束限制：**
    必填；去除首尾空格后长度不能超过20000字符；必须至少包含一个 {{variable}} 格式的模板变量，模板变量会在评估时被 test_case 中的值替换。
    **取值范围：**
    1~20000字符，且必须包含至少一个 {{变量名}} 占位符。
    **默认取值：**
    不涉及。
  --geval_config.evaluation_steps.[N]
    optional    array<string>    body    **参数解释：**
    评估步骤，指导大模型按步骤进行评估打分，可省略。
    **约束限制：**
    可选；数量不能超过10个；每个步骤去除首尾空格后长度需在1~200字符之间，不能为空。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --geval_config.model_config.model_config.frequency_penalty
    optional    number    body    **参数解释：**  
    频率惩罚系数，降低内容重复倾向。
    **取值范围：**  
    -2.0到2.0。
  --geval_config.model_config.model_config.max_tokens
    optional    integer    body    **参数解释：**  
    单次推理生成的最大Token数量限制。
    **取值范围：**  
    1-32000。
  --geval_config.model_config.model_config.model_id
    optional    string    body    **参数解释：**  
    指定调用的大模型唯一标识符，通过模型列表接口获取。
  --geval_config.model_config.model_config.model_name
    optional    string    body    **参数解释：**  
    模型的显示名称。
    **取值范围：**  
    任意字符串。
  --geval_config.model_config.model_config.temperature
    optional    number    body    **参数解释：**  
    采样温度参数，用于控制输出的随机性。数值低更聚焦，数值高更具创造性。
    **取值范围：**  
    0.0到2.0。
  --geval_config.model_config.model_config.top_p
    optional    number    body    **参数解释：**  
    核采样参数。
    **取值范围：**  
    0.0到1.0。
  --geval_config.model_config.system_prompt
    optional    string    body    **参数解释：**
    系统提示词（System Prompt），定义模型的角色与规则。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --geval_config.rubric.[N].reference_outcome
    optional    string    body    **参数解释：**
    该分数档位对应的参考输出描述，作为大模型评分的锚点文本。
    **约束限制：**
    必填；去除首尾空格后长度需在1~200字符之间，不能为空或纯空白。
    **取值范围：**
    1~200字符。
    **默认取值：**
    不涉及。
  --geval_config.rubric.[N].score
    optional    number    body    **参数解释：**
    该档位对应的评估得分。
    **约束限制：**
    必须为0~1之间的数值，且不能与其他档位的score重复。
    **取值范围：**
    0~1（闭区间）。
    **默认取值：**
    不涉及。
  --llm_config.model_config.frequency_penalty
    optional    number    body    **参数解释：**  
    频率惩罚系数，降低内容重复倾向。
    **取值范围：**  
    -2.0到2.0。
  --llm_config.model_config.max_tokens
    optional    integer    body    **参数解释：**  
    单次推理生成的最大Token数量限制。
    **取值范围：**  
    1-32000。
  --llm_config.model_config.model_id
    optional    string    body    **参数解释：**  
    指定调用的大模型唯一标识符，通过模型列表接口获取。
  --llm_config.model_config.model_name
    optional    string    body    **参数解释：**  
    模型的显示名称。
    **取值范围：**  
    任意字符串。
  --llm_config.model_config.temperature
    optional    number    body    **参数解释：**  
    采样温度参数，用于控制输出的随机性。数值低更聚焦，数值高更具创造性。
    **取值范围：**  
    0.0到2.0。
  --llm_config.model_config.top_p
    optional    number    body    **参数解释：**  
    核采样参数。
    **取值范围：**  
    0.0到1.0。
  --llm_config.system_prompt
    optional    string    body    **参数解释：**
    系统提示词（System Prompt），定义模型的角色与规则。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --turn_type
    optional    string    body    **参数解释：**
    评估器的轮次类型。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    - single: 单轮评估器
    - multi: 多轮评估器
    **默认取值：**
    不涉及。
  --type
    optional    string    body    **参数解释：**
    评估器的调试类型。
    **约束限制：**
    长度为0到100个字符。
    **取值范围：**
    - llm: 基于大语言模型的调试
    - code: 基于代码脚本的调试
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts DebugOpsEvaluator --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts DebugOpsEvaluator --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "evaluator_content_type": "string",
    "evaluator_id": "string",
    "evaluator_version": "string",
    "geval_config": {
      "criteria": "string",
      "evaluation_steps": [
        {}
      ],
      "model_config": {
        "model_config": {
          "frequency_penalty": 0,
          "max_tokens": 4096,
          "model_id": "1749615103",
          "model_name": "豆包·1.6·自动深度思考",
          "temperature": 0.1,
          "top_p": 0.7
        },
        "system_prompt": "system_prompt"
      },
      "rubric": [
        {
          "reference_outcome": "string",
          "score": 0
        }
      ]
    },
    "llm_config": {
      "model_config": {
        "frequency_penalty": 0,
        "max_tokens": 4096,
        "model_id": "1749615103",
        "model_name": "豆包·1.6·自动深度思考",
        "temperature": 0.1,
        "top_p": 0.7
      },
      "system_prompt": "system_prompt"
    },
    "turn_type": "multi",
    "type": "llm"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts DebugOpsEvaluator --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status_code
    integer    **参数解释：**
    调试执行的状态码。
    **取值范围：**
    遵循 HTTP 状态码或自定义业务状态码。
  error
    string    **参数解释：**
    调试过程中产生的错误详细信息。
    **取值范围：**
    描述性错误字符串。
  score
    integer    **参数解释：**
    评估器根据当前输入调试出的评分结果。
    **取值范围：**
    按评估逻辑定义的评分区间返回。
  reason
    string    **参数解释：**
    评估结果的详细理由或推导过程。
    **取值范围：**
    详细的描述性文本。
  input_token_usage
    integer    **参数解释：**
    调试请求中输入内容消耗的Token数量。
    **取值范围：**
    0到2,147,483,647之间的整数。
  output_token_usage
    integer    **参数解释：**
    调试请求中输出内容消耗的Token数量。
    **取值范围：**
    0到2,147,483,647之间的整数。
  latency
    integer    **参数解释：**
    本次调试操作的耗时。
    **取值范围：**
    0 - 2,147,483,647 之间的整数。
  id
    string    **参数解释：**
    评估结果记录ID。
  account_id
    string    **参数解释：**
    租户账号ID。
  task_id
    string    **参数解释：**
    任务ID。
  item_id
    string    **参数解释：**
    条目ID。
  session_id
    string    **参数解释：**
    会话ID。
  evaluator_id
    string    **参数解释：**
    评估器ID。
  evaluator_version
    string    **参数解释：**
    评估器版本号。
  evaluator_type
    integer    **参数解释：**
    评估器类型。
  evaluator_turn_type
    string    **参数解释：**
    评估器轮次类型。
  evaluator_content_type
    string    **参数解释：**
    评估内容类型。
  is_free
    boolean    **参数解释：**
    是否免费任务。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error": "Invalid Prompt Template",
  "input_token_usage": 386,
  "latency": 2200,
  "output_token_usage": 703,
  "reason": "回复内容过于笼统。",
  "score": 85,
  "status_code": 200
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
