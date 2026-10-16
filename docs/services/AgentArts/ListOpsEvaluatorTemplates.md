# ListOpsEvaluatorTemplates

该接口用于获取系统中的所有评估器模板信息列表，支持分页查询和条件筛选，适用于需要查看和管理评估器模板的场景。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluator-templates/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --filter_option
    optional    object    body    **参数解释：**
    用于设置获取评估器模板时的过滤条件，可以基于多个条件进行筛选。
    **约束限制：**
    过滤条件对象内包含逻辑操作和具体的条件列表。
    **取值范围：**
    - 过滤条件数量不涉及最小数量限制，最大为10000。
    - 逻辑操作（logic_op）长度不涉及最小值，最大长度为100。示例值为And。
    - tag_key长度不涉及最小值，最大长度为100。示例值为Category。
    - 操作（operator）长度不涉及最小值，最大长度为100。示例值为In。
    - 值（value）长度不涉及最小值，最大长度为100。示例值为LLM。
    **默认取值：**
    不涉及。
  --page_number
    optional    integer    body    **参数解释：**
    指定获取的页码，用于控制数据分页的页数定位。
    **约束限制：**
    必须为0到10,000之间的整数。
    **取值范围：**
    类型为整数，取值范围为0-10000的整数。
    **默认取值：**
    不涉及。
  --page_size
    optional    integer    body    **参数解释：**
    指定每次请求返回的评估器模板数量，用于控制每次分页返回的数据量。
    **约束限制：**
    必须为0到10,000 之间的整数。
    **取值范围：**
    类型为整数，取值范围为0-10000的整数。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsEvaluatorTemplates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsEvaluatorTemplates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "filter_option": "value",
    "page_number": 1,
    "page_size": 1
  }
}
```

```bash
hcloud AgentArts ListOpsEvaluatorTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  evaluator_templates.[N].evaluator_type
    integer    **参数解释：**
    评估器类型标识。
    **取值范围：**
    0到2,147,483,647。
  evaluator_templates.[N].template_id
    string    **参数解释：**
    评估器模板的唯一ID。
    **取值范围：**
    由系统生成的数字字符串。
  evaluator_templates.[N].popularity
    string    **参数解释：**
    流行度表示评估器在用户中的受欢迎程度和使用频率。
    **取值范围：**
    数字形式的字符串。
  evaluator_templates.[N].base_info.created_at
    string    **参数解释：**
    评估器的创建时间。
  evaluator_templates.[N].base_info.created_by.user_id
    string    **参数解释：**
    资源创建者的唯一标识符。
  evaluator_templates.[N].base_info.created_by.name
    string    **参数解释：**
    资源创建者的显示名称。
  evaluator_templates.[N].base_info.created_by.avatar_url
    string    **参数解释：**
    创建者的头像链接。
  evaluator_templates.[N].base_info.updated_at
    string    **参数解释：**
    评估器的最近一次更新时间。
  evaluator_templates.[N].base_info.updated_by.user_id
    string    **参数解释：**
    最后一次更新资源的用户的ID。
  evaluator_templates.[N].base_info.updated_by.name
    string    **参数解释：**
    更新者的显示名称。
  evaluator_templates.[N].base_info.updated_by.avatar_url
    string    **参数解释：**
    更新者的头像链接。
  evaluator_templates.[N].description
    string    **参数解释：**
    评估器描述用于说明评估器的功能、用途和使用场景。
    **取值范围：**
    描述性文本。
  evaluator_templates.[N].evaluator_info.benchmark
    string    **参数解释：**
    评估器的基准测试标准或参考系。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_info.user_manual_url
    string    **参数解释：**
    用户手册网址。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_info.vendor
    string    **参数解释：**
    评估器的提供方或开发机构。
    **取值范围：**
    供应商名称。
  evaluator_templates.[N].evaluator_info.vendor_url
    string    **参数解释：**
    供应商官方资源链接。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.input_schemas.[N].json_schema
    string    **参数解释：**
    JSON格式的入参描述。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.input_schemas.[N].key
    string    **参数解释：**
    参数标识关键字。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.input_schemas.[N].support_content_types.[N]
    array<string>    **参数解释：**
    具体类型名称。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.output_schemas.[N].json_schema
    string    **参数解释：**
    JSON格式的出参描述。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.output_schemas.[N].key
    string    **参数解释：**
    输出关键字。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.prompt_evaluator.message_list.[N].role
    integer    **参数解释：**
    消息角色。
    **取值范围：**
    1: System, 2: User 等。
  evaluator_templates.[N].evaluator_content.prompt_evaluator.message_list.[N].content.text
    string    **参数解释：**
    提示词文本内容。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.prompt_evaluator.model_config.model_id
    string    **参数解释：**
    模型唯一标识。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].evaluator_content.prompt_evaluator.model_config.temperature
    number    **参数解释：**
    模型采样温度。
    **取值范围：**
    通常0.0到2.0。
  evaluator_templates.[N].evaluator_content.receive_chat_history
    boolean    **参数解释：**
    是否接收聊天记录上下文。
    **取值范围：**
    true: 接收, false: 不接收。
  evaluator_templates.[N].name
    string    **参数解释：**
    评估器显示名称。
    **取值范围：**
    不涉及。
  evaluator_templates.[N].tags.zh-CN.BusinessScenario.[N]
    array<string>    **参数解释：**
    业务场景标签。
    **取值范围：**
    如 AIGC。
  evaluator_templates.[N].tags.zh-CN.Category.[N]
    array<string>    **参数解释：**
    功能类别标签。
    **取值范围：**
    如 LLM。
  total
    integer    **参数解释：**
    符合条件的模板总数。
    **取值范围：**
    0到2,147,483,647。
  code
    integer    **参数解释：**
    API执行状态码。
    **取值范围：**
    32位整数。
  msg
    string    **参数解释：**
    响应状态描述信息。
    **取值范围：**
    不涉及。
  page_number
    integer    **参数解释：**
    当前页码。
    **约束限制：**
    不涉及。
    **取值范围：**
    正整数。
  page_size
    integer    **参数解释：**
    每页返回的记录条数。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~100。
  total_pages
    integer    **参数解释：**
    总页数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "code": 0,
  "evaluator_templates": [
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
            "key": "score"
          }
        ],
        "prompt_evaluator": {
          "message_list": [
            {
              "content": {
                "text": "string"
              },
              "role": 0
            }
          ],
          "model_config": {
            "model_id": "1749615103",
            "temperature": 0.1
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
      "popularity": "721",
      "tags": {
        "zh-CN": {
          "BusinessScenario": [
            "string"
          ],
          "Category": [
            "string"
          ]
        }
      },
      "template_id": "7569212233054421003"
    }
  ],
  "msg": "",
  "total": 30
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
