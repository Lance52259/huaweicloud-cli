# ShowOpsEvaluationModel

该接口用于通过模型ID获取特定大模型的详细元数据，包含其技术规格、版本信息、支持的协议能力及服务终点。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluation-models/{{model_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --model_id
    required    string    path    **参数解释：**
    大模型的唯一标识符（ID）。该参数用于在路径中指定当前操作所针对的具体模型资源。获取方法请参考9.1-获取模型信息 - ListOpsEvaluationModels。
    **约束限制：**
    长度为 1到100个字符。
    **取值范围：**
    存在的模型ID。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluationModel --cli-profile=profileName --model_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  msg
    string    **参数解释：**
    接口返回的提示信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  code
    integer    **参数解释：**
    接口返回的状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  model.max_tokens_top
    integer    **参数解释：**
    模型生成文本的最大长度上限。
    **取值范围：**
    0 - 10000。
  model.max_tokens_bottom
    integer    **参数解释：**
    模型生成文本的最小长度下限。
    **取值范围：**
    0 - 10000。
  model.model_id
    string    **参数解释：**
    模型的唯一标识符。
    **取值范围：**
    不涉及。
  model.model_name
    string    **参数解释：**
    模型的显示名称。
    **取值范围：**
    不涉及。
  model.temperature_top
    string    **参数解释：**
    模型生成随机性（Temperature）的上限值。
    **取值范围：**
    不涉及。
  model.temperature_bottom
    string    **参数解释：**
    模型生成随机性的下限值。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  model.top_p_top
    string    **参数解释：**
    TopP采样策略的上限值。
    **取值范围：**
    不涉及。
  model.top_p_bottom
    string    **参数解释：**
    TopP采样策略的下限值。
    **取值范围：**
    不涉及。
  model.supported_scenes.[N]
    array<string>    **参数解释：**
    模型支持的应用场景列表。
    **取值范围：**
    数组长度为0到100。可选枚举值包括：
    - evaluators：评估器场景，用于质量评估。
    - datasets-synthesis：数据合成场景，用于生成评测集。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "model": {
    "max_tokens_bottom": 45,
    "max_tokens_top": 90,
    "model_id": "mod_gpt4_v1",
    "model_name": "GPT-4-Turbo",
    "supported_scenes": [
      "a",
      "b"
    ],
    "temperature_bottom": "3",
    "temperature_top": "15",
    "top_p_bottom": "20",
    "top_p_top": "55"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.03400001",
  "error_msg": "请求错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
