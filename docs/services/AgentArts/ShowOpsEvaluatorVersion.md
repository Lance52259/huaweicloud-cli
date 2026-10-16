# ShowOpsEvaluatorVersion

该接口用于通过评估器ID与版本ID获取特定版本的详细快照信息，包括该版本固化的判分逻辑、Prompt 模板、参数权重及生效配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluators/{{evaluator_id}}/versions/{{version_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --evaluator_id
    required    string    path    **参数解释：**
    评估器的唯一标识符（ID）。该参数用于在路径中定位具体的评估逻辑或评估器实例。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --version_id
    required    string    path    **参数解释：**
    评估器的具体版本号。用于在同一评估器ID下区分不同的配置版本或逻辑迭代。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    符合版本号定义的字符串。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluatorVersion --cli-profile=profileName --evaluator_id=value --version_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  evaluator.base_info.created_at
    string    **参数解释：**
    评估器的创建时间。
  evaluator.base_info.created_by.user_id
    string    **参数解释：**
    资源创建者的唯一标识符。
  evaluator.base_info.created_by.name
    string    **参数解释：**
    资源创建者的显示名称。
  evaluator.base_info.created_by.avatar_url
    string    **参数解释：**
    创建者的头像链接。
  evaluator.base_info.updated_at
    string    **参数解释：**
    评估器的最近一次更新时间。
  evaluator.base_info.updated_by.user_id
    string    **参数解释：**
    最后一次更新资源的用户的ID。
  evaluator.base_info.updated_by.name
    string    **参数解释：**
    更新者的显示名称。
  evaluator.base_info.updated_by.avatar_url
    string    **参数解释：**
    更新者的头像链接。
  evaluator.evaluator_id
    string    **参数解释：**
    评估器的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.account_id
    string    **参数解释：**
    评估器所属的租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.name
    string    **参数解释：**
    评估器的名称，用于界面展示和检索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.description
    string    **参数解释：**
    评估器的功能描述或业务用途说明。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.evaluator_type
    integer    **参数解释：**
    评估器的类型编码，用于区分不同的逻辑实现（如自定义评估器或系统评估器）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 1：模型评估器
    - 2：代码评估器
    - 3：自适应评估器（自适应评估模式，可根据上下文与历史结果动态调整评判规则）
  evaluator.turn_type
    string    **参数解释：**
    评估器的对话轮次类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - single：单轮
    - multi：多轮
  evaluator.latest_version
    string    **参数解释：**
    评估器的最新发布的版本号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.current_version.description
    string    **参数解释：**
    当前版本的详细描述信息。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  evaluator.current_version.evaluator_content
    object    **参数解释：**
    评估器的核心配置JSON内容，包含评估逻辑、评分规则等配置项。
    **约束限制：**
    符合评估器配置JSON结构定义。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  evaluator.current_version.version
    string    **参数解释：**
    评估器的版本标识符。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    符合语义化版本格式的字符串，如"v1.0.0"。
    **默认取值：**
    不涉及。
  evaluator.current_version_id
    string    **参数解释：**
    评估器当前生效版本的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.reference_count
    integer    **参数解释：**
    该评估器被评估任务引用的次数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
  evaluator.tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluator.tags.[N].value
    string    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "versions": [
    {
      "base_info": {
        "created_at": "2026-04-10T16:58:00Z",
        "created_by": {
          "avatar_url": "avatar_url",
          "name": "name",
          "user_id": "user_id"
        },
        "updated_at": "2026-04-10T17:30:00Z",
        "updated_by": {
          "avatar_url": "https://example.com/avatar.png",
          "name": "name",
          "user_id": "user_id"
        }
      },
      "description": "优化了评估准确率逻辑",
      "evaluator_content": {
        "input_schemas": [
          {}
        ],
        "prompt_evaluator": {
          "message_list": [],
          "model_config": {
            "frequency_penalty": 0,
            "max_tokens": 4096,
            "model_id": "1749615103",
            "model_name": "豆包·1.6·自动深度思考",
            "temperature": 0.1,
            "top_p": 0.7
          },
          "prompt_source_type": 1,
          "prompt_template_key": "prompt_template_key",
          "prompt_template_name": "prompt_template_name"
        }
      },
      "evaluator_id": "evaluator_id",
      "version": "v1.2.0"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
