# ListCoreSpaceBuiltinStrategies

返回系统预置的内置记忆策略及其步骤详情，内置策略全局共享。
内置策略不可修改，用户可根据内置策略创建自定义策略。
当前包含 4 种内置策略：
- **Semantic Memory**：语义记忆提取（extraction → consolidation）
- **User Preference**：用户偏好提取（extraction → consolidation）
- **Summary**：会话摘要生成（consolidation）
- **Episodic Memory**：情景记忆提取（extraction → consolidation → reflection）


- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/space-builtin-strategies`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    每页返回的最大结果数量（条），用于分页查询。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100。
    **默认取值：**
    50。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量（条），用于分页查询时指定起始位置，从0开始。
    **约束限制：**
    不涉及。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListCoreSpaceBuiltinStrategies --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  strategies.[N].id
    string    **参数解释：**
    策略 ID，唯一标识一个记忆策略。
    **取值范围：**
    不涉及。
  strategies.[N].name
    string    **参数解释：**
    策略名称，用于标识和区分不同的记忆策略。
    **取值范围：**
    不涉及。
  strategies.[N].type
    string    **参数解释：**
    策略名称，用于标识和区分不同的记忆策略。
    - **semantic**：语义记忆提取（extraction → consolidation）
    - **user_preference**：用户偏好提取（extraction → consolidation）
    - **summary**：会话摘要生成（consolidation）
    - **episodic**：情景记忆提取（extraction → consolidation → reflection）
    **取值范围：**
    不涉及。
  strategies.[N].steps.[N].step_order
    integer    **参数解释：**
    步骤执行顺序（从 1 开始）。
    **取值范围：**
    不涉及。
  strategies.[N].steps.[N].step_type
    string    **参数解释：**
    步骤类型，决定记忆策略中该步骤的执行逻辑。
    **取值范围：**
    - extraction: 提取
    - consolidation: 合并
    - reflection: 反思
  strategies.[N].steps.[N].isolation_level
    string    **参数解释：**
    隔离级别。
    **取值范围：**
    - actor: 按用户隔离记忆
    - session: 按会话隔离
    - null: step_type=extraction时，isolation_level=null
  strategies.[N].steps.[N].instruction
    string    **参数解释：**
    步骤指令（Prompt 模板）。
    **取值范围：**
    不涉及。
  strategies.[N].steps.[N].output_schema
    string    **参数解释：**
    输出格式模板。
    **取值范围：**
    不涉及。
  total
    integer    **参数解释：**
    内置策略总数（个）。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "strategies": [
    {
      "id": "string",
      "name": "string",
      "steps": [
        {
          "instruction": "string",
          "isolation_level": "actor",
          "output_schema": "string",
          "step_order": 0,
          "step_type": "extraction"
        }
      ],
      "type": "semantic"
    }
  ],
  "total": 0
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
