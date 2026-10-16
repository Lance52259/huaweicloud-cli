# ListOpsEvaluators

该接口用于分页查询当前租户下所有已注册的评估器信息，支持按名称、类型或创建时间进行过滤评估器。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/evaluators/list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --builtin
    optional    boolean    body    **参数解释：**
    是否为系统预置评估器的过滤开关。
    **约束限制：**
    布尔值。
    **取值范围：**
    - true: 仅查询预置评估器
    - false: 仅查询用户自定义评估器
    **默认取值：**
    无（查询全部）。
  --filter_option.filters.filter_conditions.[N]
    optional    array<object>    body    **参数解释：**
    具体的过滤条件列表。每个元素为一个JSON格式的字符串。
    **约束限制：**
    数组长度为0到10000。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --filter_option.filters.logic_op
    optional    string    body    **参数解释：**
    过滤条件的逻辑运算符。And表示全显，Or表示任一。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    And, Or。
    **默认取值：**
    不涉及。
  --page_number
    optional    integer    body    **参数解释：**
    分页查询的当前页码。
    **约束限制：**
    0到10000。
    **取值范围：**
    0到10000 之间的整数。
    **默认取值：**
    1。
  --page_size
    optional    integer    body    **参数解释：**
    分页查询时每页返回的记录数量。
    **约束限制：**
    0到10000。
    **取值范围：**
    0到10000之间的整数。
    **默认取值：**
    10。
  --tag_key_exists.[N]
    optional    array<string>    body    **参数解释：**
    需要匹配的包含该标签名称的资源。数组元素为字符串类型，每个元素最大长度128。
    **约束限制：**
    数组元素最小数量为0，最大数量为10，每个元素最大长度为128个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tag_key_matches.[N]
    optional    array<string>    body    **参数解释：**
    需要匹配的包含该标签的资源，需要和tag_value_matches条件配合使用。数组元素为字符串类型，每个元素最大长度128。
    **约束限制：**
    tag_key_matches和tag_value_matches按索引位置配对。数组元素最小数量为0，最大数量为10，每个元素最大长度为128个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --tag_match_policy
    optional    string    body    **参数解释：**
    标签匹配模式，仅针对tag_key_exists、tag_key_matches、tag_value_matches参数生效。
    **约束限制：**
    不涉及。
    **取值范围：**
    - ALL：所有标签都必须匹配
    - ANY：任意一个标签匹配即可
    **默认取值：**
    ALL。
  --tag_value_matches.[N]
    optional    array<string>    body    **参数解释：**
    需要匹配的包含该标签值的资源，需要和tag_key_matches条件配合使用。数组元素为字符串类型，每个元素最大长度255。
    **约束限制：**
    tag_key_matches和tag_value_matches按索引位置配对。数组元素最小数量为0，最大数量为10，每个元素最大长度为255个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts ListOpsEvaluators --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListOpsEvaluators --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "builtin": true,
    "filter_option": {
      "filters": {
        "filter_conditions": [
          {}
        ],
        "logic_op": "value"
      }
    },
    "page_number": 1,
    "page_size": 1,
    "tag_key_exists": [
      {}
    ],
    "tag_key_matches": [
      {}
    ],
    "tag_match_policy": "value",
    "tag_value_matches": [
      {}
    ]
  }
}
```

```bash
hcloud AgentArts ListOpsEvaluators --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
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
  evaluators.[N].base_info.created_at
    string    **参数解释：**
    评估器的创建时间。
  evaluators.[N].base_info.created_by.user_id
    string    **参数解释：**
    资源创建者的唯一标识符。
  evaluators.[N].base_info.created_by.name
    string    **参数解释：**
    资源创建者的显示名称。
  evaluators.[N].base_info.created_by.avatar_url
    string    **参数解释：**
    创建者的头像链接。
  evaluators.[N].base_info.updated_at
    string    **参数解释：**
    评估器的最近一次更新时间。
  evaluators.[N].base_info.updated_by.user_id
    string    **参数解释：**
    最后一次更新资源的用户的ID。
  evaluators.[N].base_info.updated_by.name
    string    **参数解释：**
    更新者的显示名称。
  evaluators.[N].base_info.updated_by.avatar_url
    string    **参数解释：**
    更新者的头像链接。
  evaluators.[N].evaluator_id
    string    **参数解释：**
    评估器的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].account_id
    string    **参数解释：**
    评估器所属的租户账号ID。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].name
    string    **参数解释：**
    评估器的名称，用于界面展示和检索。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].description
    string    **参数解释：**
    评估器的功能描述或业务用途说明。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].evaluator_type
    integer    **参数解释：**
    评估器的类型编码，用于区分不同的逻辑实现（如自定义评估器或系统评估器）。
    **约束限制：**
    不涉及。
    **取值范围：**
    - 1：模型评估器
    - 2：代码评估器
    - 3：自适应评估器（自适应评估模式，可根据上下文与历史结果动态调整评判规则）
  evaluators.[N].turn_type
    string    **参数解释：**
    评估器的对话轮次类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - single：单轮
    - multi：多轮
  evaluators.[N].latest_version
    string    **参数解释：**
    评估器的最新发布的版本号。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].current_version.description
    string    **参数解释：**
    当前版本的详细描述信息。
    **约束限制：**
    长度为0到10000个字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  evaluators.[N].current_version.evaluator_content
    object    **参数解释：**
    评估器的核心配置JSON内容，包含评估逻辑、评分规则等配置项。
    **约束限制：**
    符合评估器配置JSON结构定义。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  evaluators.[N].current_version.version
    string    **参数解释：**
    评估器的版本标识符。
    **约束限制：**
    0到10000字符。
    **取值范围：**
    符合语义化版本格式的字符串，如"v1.0.0"。
    **默认取值：**
    不涉及。
  evaluators.[N].current_version_id
    string    **参数解释：**
    评估器当前生效版本的唯一标识符。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].reference_count
    integer    **参数解释：**
    该评估器被评估任务引用的次数。
    **约束限制：**
    不涉及。
    **取值范围：**
    非负整数。
  evaluators.[N].tags.[N].key
    string    **参数解释：**
    标签键名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
  evaluators.[N].tags.[N].value
    string    **参数解释：**
    标签值，存储该标签键对应的具体内容。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度0-256个字符。
    **默认取值：**
    不涉及。
  total
    integer    **参数解释**
    符合当前过滤条件的评估器总记录数，常用于分页。
    **取值范围**
    非负整数。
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
  "evaluators": [
    {
      "account_id": "6c2347447776dc",
      "base_info": {
        "created_at": "2026-04-13T17:34:08.696Z",
        "created_by": {
          "account_id": "6c23f0482474776dc",
          "name": "ARM301_Versatile_z30038842_01"
        },
        "updated_at": "2026-04-13T17:34:08.696Z",
        "updated_by": {
          "account_id": "6c2474176dc",
          "name": "ARM301_Versatile_z30038842_01"
        }
      },
      "current_version": {
        "account_id": "6c23f0482eb54863ba41cc42dab176dc",
        "base_info": {
          "created_at": "2026-04-13T17:34:08.696Z",
          "created_by": {
            "account_id": "6c23f048232242564277b176dc",
            "name": "ARM301_Versatile_z30038842_01"
          },
          "updated_at": "2026-04-13T17:34:08.696Z",
          "updated_by": {
            "account_id": "6c6454bhh2dab176dc",
            "name": "ARM301_Versatile_z30038842_01"
          }
        },
        "description": "test1776101648491bmUF",
        "evaluator_content": {
          "input_schemas": [
            {
              "key": "input",
              "support_content_types": [
                "Text"
              ]
            },
            {
              "key": "actual_output",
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
                  "text": "# Role\n你是一位极其“挑剔”的文字编辑与信息效率审计专家。"
                },
                "role": 1
              }
            ],
            "model_config": {
              "frequency_penalty": 0,
              "max_tokens": 3000,
              "model_id": "deepseek-v3.2",
              "model_name": "deepseek-v3.2",
              "temperature": 0.1,
              "top_p": 0.3
            }
          }
        },
        "evaluator_id": "23b9ff4f-79cb-44a8-8ffd-5d3d0fd8e1a8",
        "reference_count": 0,
        "version": "0.0.1",
        "version_description": ""
      },
      "current_version_id": "",
      "description": "test1776101648491bmUF",
      "evaluator_id": "23b9ff4f-79cb-44a8-8ffd-5d3d0fd8e1a8",
      "evaluator_type": 1,
      "latest_version": "0.0.1",
      "name": "test1776101648491bmUF",
      "reference_count": 0,
      "turn_type": "single"
    }
  ],
  "page_number": 1,
  "page_size": 100,
  "total": 22,
  "total_pages": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
