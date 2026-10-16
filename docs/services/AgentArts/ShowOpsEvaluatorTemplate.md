# ShowOpsEvaluatorTemplate

该接口用于根据模板ID获取特定评估器模板的详细信息，支持查询模板的完整配置和使用说明，适用于需要深入了解特定模板配置的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/evaluator-templates/{{template_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --template_id
    required    string    path    **参数解释：**
    模板的唯一标识符（ID）。该参数用于在API路径中定位特定的配置模板或评估模板资源。
    **约束限制：**
    长度为1到100个字符的字符串。
    **取值范围：**
    通常由英文、数字、中划线（-）及下划线（_）组成，建议字符位数不超过 64 位。
    **默认取值：**
    不涉及。
```

## 请求示例

```bash
hcloud AgentArts ShowOpsEvaluatorTemplate --cli-profile=profileName --template_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  code
    integer    **参数解释：**
    API执行状态码。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  msg
    string    **参数解释：**
    响应状态描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  template.base_info.created_at
    string    **参数解释：**
    评估器的创建时间。
  template.base_info.created_by.user_id
    string    **参数解释：**
    资源创建者的唯一标识符。
  template.base_info.created_by.name
    string    **参数解释：**
    资源创建者的显示名称。
  template.base_info.created_by.avatar_url
    string    **参数解释：**
    创建者的头像链接。
  template.base_info.updated_at
    string    **参数解释：**
    评估器的最近一次更新时间。
  template.base_info.updated_by.user_id
    string    **参数解释：**
    最后一次更新资源的用户的ID。
  template.base_info.updated_by.name
    string    **参数解释：**
    更新者的显示名称。
  template.base_info.updated_by.avatar_url
    string    **参数解释：**
    更新者的头像链接。
  template.description
    string    **参数解释：**
    描述用于详细说明评估器的功能、用途和应用场景。
    **取值范围：**
    描述性字符串。
  template.evaluator_content.input_schemas.[N].json_schema
    string    **参数解释：**
    JSON入参描述输入参数的数据结构。
    **取值范围：**
    符合JSONSchema标准的字符串。
  template.evaluator_content.input_schemas.[N].key
    string    **参数解释：**
    关键字用于标识和引用输入参数。
    **取值范围：**
    合法的参数标识符。
  template.evaluator_content.input_schemas.[N].support_content_types.[N]
    array<string>    **参数解释：**
    条目表示支持的具体内容类型。
    **取值范围：**
    Text, Image 等。
  template.evaluator_content.output_schemas.[N].json_schema
    string    **参数解释：**
    JSON出参描述输出返回值的数据结构。
    **取值范围：**
    符合JSONSchema 标准的字符串。
  template.evaluator_content.output_schemas.[N].key
    string    **参数解释：**
    关键字用于标识输出参数。
    **取值范围：**
    合法的参数标识符。
  template.evaluator_content.output_schemas.[N].support_content_types.[N]
    array<string>    **参数解释：**
    内容类型条目。
    **取值范围：**
    Text。
  template.evaluator_content.prompt_evaluator.message_list.[N].content.content_type
    string    **参数解释：**
    类型标识提示词内容的表现形式。
    **取值范围：**
    Text。
  template.evaluator_content.prompt_evaluator.message_list.[N].content.format
    integer    **参数解释：**
    格式标识提示词内容的结构化形式。
    **取值范围：**
    不涉及。
  template.evaluator_content.prompt_evaluator.message_list.[N].content.text
    string    **参数解释：**
    提示词的具体文本信息。
    **取值范围：**
    不涉及。
  template.evaluator_content.prompt_evaluator.message_list.[N].role
    integer    **参数解释：**
    角色标识消息发送者的身份。
    **取值范围：**
    1 (系统), 2 (用户)。
  template.evaluator_content.prompt_evaluator.model_config.max_tokens
    integer    **参数解释：**
    最大Token限制模型生成长度。
    **取值范围：**
    由具体模型能力决定。
  template.evaluator_content.prompt_evaluator.model_config.model_id
    string    **参数解释：**
    模型的唯一标识符。
    **取值范围：**
    系统预置的模型ID。
  template.evaluator_content.prompt_evaluator.model_config.model_name
    string    **参数解释：**
    模型的显示名称。
    **取值范围：**
    不涉及。
  template.evaluator_content.prompt_evaluator.model_config.temperature
    number    **参数解释：**
    温度控制生成内容的随机性。
    **取值范围：**
    不涉及。
  template.evaluator_content.prompt_evaluator.model_config.top_p
    number    **参数解释：**
    核采样控制词汇选择范围。
    **取值范围：**
    不涉及。
  template.evaluator_content.receive_chat_history
    boolean    **参数解释：**
    标识是否需要接收对话历史。
    **取值范围：**
    true (是), false (否)。
  template.evaluator_info.benchmark
    string    **参数解释：**
    评估器的测试标准或参考系。
    **取值范围：**
    不涉及。
  template.evaluator_info.user_manual_url
    string    **参数解释：**
    指向评估器用户手册的网址。
    **取值范围：**
    不涉及。
  template.evaluator_info.vendor
    string    **参数解释：**
    评估器的提供方标识。
    **取值范围：**
    不涉及。
  template.evaluator_info.vendor_url
    string    **参数解释：**
    供应商的官方网址。
    **取值范围：**
    不涉及。
  template.evaluator_type
    integer    **参数解释：**
    评估器的分类类型。
    **取值范围：**
    不涉及。
  template.name
    string    **参数解释：**
    评估器的名字。
    **取值范围：**
    不涉及。
  template.popularity
    string    **参数解释：**
    受欢迎程度分值。
    **取值范围：**
    字符串形式的数字。
  template.tags.zh-CN.BusinessScenario.[N]
    array<string>    **参数解释：**
    业务场景标签。
    **取值范围：**
    不涉及。
  template.tags.zh-CN.Category.[N]
    array<string>    **参数解释：**
    类型标签标识技术领域。
    **取值范围：**
    不涉及。
  template.tags.zh-CN.Name.[N]
    array<string>    **参数解释：**
    名字标签标识功能特点。
    **取值范围：**
    不涉及。
  template.tags.zh-CN.Objective.[N]
    array<string>    **参数解释：**
    目标标签反映核心价值。
    **取值范围：**
    不涉及。
  template.tags.zh-CN.TargetType.[N]
    array<string>    **参数解释：**
    目标类型标签标识处理对象。
    **取值范围：**
    不涉及。
  template.template_id
    string    **参数解释：**
    评估器模板的唯一ID。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "template": {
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
    "description": "输出是否引用了文本中的真实引用",
    "evaluator_content": {
      "input_schemas": [
        {
          "json_schema": "{\"type\": \"string\"}",
          "key": "input",
          "support_content_types": [
            "Text"
          ]
        }
      ],
      "output_schemas": [
        {
          "json_schema": "{\"type\": \"number\"}",
          "key": "score",
          "support_content_types": [
            "Text"
          ]
        }
      ],
      "prompt_evaluator": {
        "message_list": [
          {
            "content": {
              "content_type": "Text",
              "format": 1,
              "text": "string"
            },
            "role": 1
          }
        ],
        "model_config": {
          "max_tokens": 4096,
          "model_id": "1749615103",
          "model_name": "豆包·1.6·自动深度思考",
          "temperature": 0.1,
          "top_p": 0.7
        }
      },
      "receive_chat_history": false
    },
    "evaluator_info": {
      "benchmark": "",
      "user_manual_url": "",
      "vendor": "CozeLoop",
      "vendor_url": ""
    },
    "evaluator_type": 1,
    "name": "相关性",
    "popularity": "700",
    "tags": {
      "zh-CN": {
        "BusinessScenario": [
          "AIGC"
        ],
        "Category": [
          "LLM"
        ],
        "Name": [
          "相关性"
        ],
        "Objective": [
          "内容质量"
        ],
        "TargetType": [
          "文本"
        ]
      }
    },
    "template_id": "20260126"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
