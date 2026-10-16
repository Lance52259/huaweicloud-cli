# ListOpsEvaluatorFilterOptions

该接口用于获取评估器列表页面可用的筛选维度及其枚举值。
前端通过此接口动态渲染筛选下拉框，帮助用户快速定位所需的评估器。

**返回的筛选项包括：**
- evaluator_type: 评估器类型（模型判定/代码判定/自适应判定）
- turn_type: 对话轮次类型（单轮/多轮）
- evaluator_content_type: 内容类型（文本/轨迹）
- evaluator_objective_type: 评估目标类型（任务完成/输出质量/安全/工具调用/轨迹质量）

**典型应用场景：**
用户在评估器列表页面选择筛选条件时，前端调用此接口获取可选的筛选项。


- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluator-filter-options`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
```

## 请求示例

```bash
hcloud AgentArts ListOpsEvaluatorFilterOptions --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  filter_options.evaluator_type.[N]
    array<integer>    **参数解释：**
    评估器类型筛选项。
    
    **约束限制：**
    至少包含 1 个选项，最多包含 3 个选项。
    
    **取值范围：**
    - 1: 模型判定
    - 2: 代码判定
    - 3: 自适应判定
    
    **默认取值：**
    不涉及。
  filter_options.turn_type.[N]
    array<string>    **参数解释：**
    对话轮次类型筛选项。
    
    **约束限制：**
    至少包含 1 个选项，最多包含 2 个选项。
    
    **取值范围：**
    - single: 单轮对话
    - multi: 多轮对话
    
    **默认取值：**
    不涉及。
  filter_options.evaluator_content_type.[N]
    array<string>    **参数解释：**
    评估内容类型筛选项。
    
    **约束限制：**
    至少包含 1 个选项，最多包含 2 个选项。
    
    **取值范围：**
    - text: 文本
    - trajectory: 轨迹
    
    **默认取值：**
    不涉及。
  filter_options.evaluator_objective_type.[N]
    array<string>    **参数解释：**
    评估目标类型筛选项。
    
    **约束限制：**
    至少包含 1 个选项，最多包含 5 个选项。
    
    **取值范围：**
    - TASK_COMPLETION: 评估任务是否完成
    - OUTPUT_QUALITY: 评估输出内容的质量
    - SECURITY: 评估内容安全性
    - TOOL_INVOCATION: 评估工具调用的合理性
    - TRAJECTORY_QUALITY: 评估 Agent 轨迹的质量
    
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "filter_options": {
    "evaluator_content_type": [
      "text",
      "trajectory"
    ],
    "evaluator_objective_type": [
      "TASK_COMPLETION",
      "OUTPUT_QUALITY",
      "SECURITY",
      "TOOL_INVOCATION",
      "TRAJECTORY_QUALITY"
    ],
    "evaluator_type": [
      1,
      2,
      3
    ],
    "turn_type": [
      "single",
      "multi"
    ]
  }
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "EVAL.80000001",
  "error_msg": "服务器内部错误",
  "request_id": "550e8400-e29b-41d4-a716-446655440000"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
