# UpdateCoreSpaceCustomizedStrategy

更新指定Space下的自定义记忆策略配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/spaces/{{space_id}}/strategies/customized/{{strategy_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --space_id
    required    string    path    **参数解释：** 
    记忆库 ID，唯一标识一个记忆库，可以通过AgentArts智能体记忆库控制台或者记忆库查询接口获取。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --strategy_id
    required    string    path    **参数解释：**
    记忆策略 ID，唯一标识一个记忆策略，可通过"创建自定义策略"或"列出策略"接口获取。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    长度1-48字符。
    **默认取值：**
    不涉及。
  --body.name
    optional    string    body    **参数解释：** 
    策略名称，用于标识和区分不同的记忆策略。
    **约束限制：** 
    仅支持字母、数字和中划线。
    **取值范围：** 
    长度1-48字符。
    **默认取值：**
    不涉及。
  --body.steps.[N].instruction
    optional    string    body    **参数解释：**
    步骤指令（Prompt 模板）。
    **约束限制：**
    长度不超过50000字符。
    **取值范围：**
    长度0-50000字符。
    **默认取值：**
    不传使用默认模板。
  --body.steps.[N].step_order
    optional    integer    body    **参数解释：**
    步骤执行顺序，从 1 开始。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-20
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateCoreSpaceCustomizedStrategy --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCoreSpaceCustomizedStrategy --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "body": {
      "name": "value",
      "steps": [
        {
          "instruction": "value",
          "step_order": 1
        }
      ]
    }
  },
  "path": {
    "space_id": "value",
    "strategy_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateCoreSpaceCustomizedStrategy --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  body.id
    string    **参数解释：**
    策略 ID。
    **取值范围：**
    不涉及。
  body.name
    string    **参数解释：**
    策略名称。
    **取值范围：**
    不涉及。
  body.type
    string    **参数解释：**
    策略类型。
    当前包含 4 种内置策略：
    - **semantic**：语义记忆提取（extraction → consolidation）
    - **user_preference**：用户偏好提取（extraction → consolidation）
    - **summary**：会话摘要生成（consolidation）
    - **episodic**：情景记忆提取（extraction → consolidation → reflection）       
    **取值范围：**
    不涉及。
  body.origin_type
    string    **参数解释：**
    策略来源类型。
    **取值范围：**
    - builtin: 系统内置
    - user: 用户自定义
  body.steps.[N].id
    string    **参数解释：**
    步骤 ID。
    **取值范围：**
    不涉及。
  body.steps.[N].step_order
    integer    **参数解释：**
    步骤执行顺序。
    **取值范围：**
    不涉及。
  body.steps.[N].step_type
    string    **参数解释：**
    步骤类型。
    **取值范围：**
    - extraction: 提取
    - consolidation: 合并
    - reflection: 反思
  body.steps.[N].isolation_level
    string    **参数解释：**
    隔离级别。
    **取值范围：**
    - actor: 按用户隔离
    - session: 按会话隔离
    - null: step_type=extraction时，isolation_level=null
  body.steps.[N].instruction
    string    **参数解释：**
    步骤指令。
    **取值范围：**
    不涉及。
  body.steps.[N].output_schema
    string    **参数解释：**
    输出格式模板。
    **取值范围：**
    不涉及。
  body.steps.[N].enabled
    boolean    **参数解释：**
    是否启用。
    **取值范围：**
    不涉及。
  body.steps.[N].created_at
    string    **参数解释：**
    创建时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.steps.[N].updated_at
    string    **参数解释：**
    更新时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.created_at
    string    **参数解释：**
    创建时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.updated_at
    string    **参数解释：**
    更新时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "created_at": "string",
    "id": "string",
    "name": "string",
    "origin_type": "builtin",
    "steps": [
      {
        "created_at": "string",
        "enabled": true,
        "id": "string",
        "instruction": "string",
        "isolation_level": "actor",
        "output_schema": "string",
        "step_order": 0,
        "step_type": "extraction",
        "updated_at": "string"
      }
    ],
    "type": "semantic",
    "updated_at": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
