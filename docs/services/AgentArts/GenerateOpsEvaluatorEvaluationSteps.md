# GenerateOpsEvaluatorEvaluationSteps

该接口用于根据用户提供的规则描述(criteria)，利用大模型自动生成结构化的评估步骤。
通过自适应的方式降低用户编写评估提示词的门槛，提升评估器配置效率。

**约束限制：**
- criteria长度必须在1到20000之间。
- criteria必须包含{{}}格式的变量。
- 变量需用双大括号包裹。

**典型应用场景：**
用户在创建自定义评估器时，只需输入自然语言描述的规则描述，系统即可自动生成规范的评估步骤。


- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluators/evaluation-steps/generate`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --criteria
    required    string    body    **参数解释：**
    评估标准描述，用于告知模型需要评估的维度和判断依据。
    
    **约束限制：**
    - 长度必须在1到20000字符之间。
    - 必须包含至少一个用双大括号{{}}包裹的变量。
    
    **取值范围：**
    符合自然语言规范的文本，支持中英文。
    
    **示例取值：**
    "评估{{actual_output}}是否准确回答了{{input}}，并与{{reference_output}}进行对比"
  --language
    optional    string    body    **参数解释：**
    生成评估步骤使用的语言。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --model_config.max_tokens
    optional    integer    body    **参数解释：**
    模型生成的最大token数量，用于控制输出长度。
    
    **约束限制：**
    必须为正整数。
    
    **取值范围：**
    1到8192。
    
    **默认取值：**
    1000。
  --model_config.model_id
    optional    string    body    **参数解释：**
    用于生成评估步骤的大模型标识符。
    
    **约束限制：**
    必须是系统支持的模型ID。
    
    **取值范围：**
    1到128个字符，支持英文、数字、点号、下划线（_）、中划线（-）和冒号。
    
    **默认取值：**
    不涉及。
  --model_config.temperature
    optional    number    body    **参数解释：**
    温度参数，控制模型输出的随机性和创造性。值越低输出越确定，值越高输出越多样。
    
    **约束限制：**
    必须在0到1之间。
    
    **取值范围：**
    0到1。
    
    **默认取值：**
    0.1。
  --model_config.top_p
    optional    number    body    **参数解释：**
    核采样参数，控制模型从概率累积分布中采样的范围。
    
    **约束限制：**
    必须在0到1之间。
    
    **取值范围：**
    0到1。
    
    **默认取值：**
    0.3。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts GenerateOpsEvaluatorEvaluationSteps --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts GenerateOpsEvaluatorEvaluationSteps --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "criteria": "评估{{actual_output}}是否准确回答了{{input}}，并与{{reference_output}}进行对比",
    "language": "string",
    "model_config": {
      "max_tokens": 1000,
      "model_id": "deepseek-v3.2",
      "temperature": 0.1,
      "top_p": 0.3
    }
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts GenerateOpsEvaluatorEvaluationSteps --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  evaluation_steps.[N]
    array<string>    **参数解释：**
    生成的评估步骤列表，每个元素是一个独立的评估步骤描述。
    
    **约束限制：**
    列表不为空，最多返回10条评估步骤；每个步骤长度为1到200个字符。
    
    **取值范围：**
    符合评估任务要求的自然语言步骤。
    
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "evaluation_steps": [
    "阅读 input，明确用户提出的问题和期望回答范围。",
    "阅读 retrieval_context，提取可用于支持回答的关键事实。",
    "检查 actual_output 中的核心结论是否能被 retrieval_context 明确支持。"
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "EVAL.40000001",
  "error_msg": "criteria 长度必须在 10 到 2000 字符之间"
}
```
### 错误响应示例（HTTP 422）

```json
{
  "error_code": "EVAL.60000001",
  "error_msg": "生成评估步骤失败"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
