# ListOpsEvaluatorVersions

该接口用于查询指定评估器下所有已发布的历史版本列表，提供各版本的发布时间、逻辑快照及版本状态。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluators/{{evaluator_id}}/versions`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --evaluator_id
    required    string    path    **参数解释：**
    评估器的唯一标识符（ID）。该参数用于在API路径中定位具体的评估逻辑或评估器实例。
    **约束限制：**
    长度为0到10000个字符的字符串。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    单次查询返回的最大记录数量。用于控制分页查询时每页显示的数据条数。
    **约束限制：**
    与offset参数配合使用实现分页查询。
    **取值范围：**
    1-100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    分页查询的起始偏移量。用于指定从满足条件的第几条记录开始返回，常与 limit参数配合实现分页功能。
    **约束限制：**
    与limit参数配合使用实现分页查询。
    **取值范围：**
    0~10000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListOpsEvaluatorVersions --cli-profile=profileName --evaluator_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    数据总数。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  versions.[N].evaluator_id
    string    **参数解释：**
    评估器的唯一标识符。
    **取值范围：**
    不涉及。
  versions.[N].version
    string    **参数解释：**
    评估器的具体版本号，用于区分不同的逻辑迭代。
    **取值范围：**
    不涉及。
  versions.[N].description
    string    **参数解释：**
    该版本的变更详细说明或备注。
    **取值范围：**
    不涉及。
  versions.[N].base_info.created_at
    string    **参数解释：**
    评估器的创建时间。
  versions.[N].base_info.created_by.user_id
    string    **参数解释：**
    资源创建者的唯一标识符。
  versions.[N].base_info.created_by.name
    string    **参数解释：**
    资源创建者的显示名称。
  versions.[N].base_info.created_by.avatar_url
    string    **参数解释：**
    创建者的头像链接。
  versions.[N].base_info.updated_at
    string    **参数解释：**
    评估器的最近一次更新时间。
  versions.[N].base_info.updated_by.user_id
    string    **参数解释：**
    最后一次更新资源的用户的ID。
  versions.[N].base_info.updated_by.name
    string    **参数解释：**
    更新者的显示名称。
  versions.[N].base_info.updated_by.avatar_url
    string    **参数解释：**
    更新者的头像链接。
  versions.[N].evaluator_content.prompt_evaluator.message_list.[N]
    array<object>    **参数解释：**
    消息列表，包含评估过程中的对话记录或消息对象。
  versions.[N].evaluator_content.prompt_evaluator.model_config.model_id
    string    **参数解释：**  
    指定调用的大模型唯一标识符，通过模型列表接口获取。
  versions.[N].evaluator_content.prompt_evaluator.model_config.model_name
    string    **参数解释：**  
    模型的显示名称。
    **取值范围：**  
    任意字符串。
  versions.[N].evaluator_content.prompt_evaluator.model_config.temperature
    number    **参数解释：**  
    采样温度参数，用于控制输出的随机性。数值低更聚焦，数值高更具创造性。
    **取值范围：**  
    0.0到2.0。
  versions.[N].evaluator_content.prompt_evaluator.model_config.max_tokens
    integer    **参数解释：**  
    单次推理生成的最大Token数量限制。
    **取值范围：**  
    1-32000。
  versions.[N].evaluator_content.prompt_evaluator.model_config.top_p
    number    **参数解释：**  
    核采样参数。
    **取值范围：**  
    0.0到1.0。
  versions.[N].evaluator_content.prompt_evaluator.model_config.frequency_penalty
    number    **参数解释：**  
    频率惩罚系数，降低内容重复倾向。
    **取值范围：**  
    -2.0到2.0。
  versions.[N].evaluator_content.prompt_evaluator.prompt_source_type
    integer    **参数解释：**
    提示词（Prompt）的来源类型。
  versions.[N].evaluator_content.prompt_evaluator.prompt_template_key
    string    **参数解释：**
    提示词模板的唯一关键字（Key）。
  versions.[N].evaluator_content.prompt_evaluator.prompt_template_name
    string    **参数解释：**
    提示词模板的显示名称。
  versions.[N].evaluator_content.input_schemas.[N]
    array<object>    **参数解释：**
    评估器输入参数的Schema定义列表。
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
