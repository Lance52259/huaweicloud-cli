# SearchCoreSpaceMemories

基于向量相似度搜索 Space 中的长期记忆。

**调用链路**：
1. 校验 IAM Token，获取 project_id
2. 根据 space_id 查询 CtrlDB 获取 Space 记录（含 cell_id）
3. 校验 Space 归属当前 project_id
4. 根据 cell_id 查询 Cell 配置获取 Access 服务地址
5. 携带 X-Internal-Token 调用 Access 内部搜索接口
6. 透传响应


- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/spaces/{{space_id}}/memories/search`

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
  --actor_id
    optional    string    body    **参数解释：** 
    按 Actor ID 过滤，仅返回指定 Actor 关联的记录。Actor ID 用于标识对话参与者。
    **约束限制：** 
    不涉及。
    **取值范围：**
    长度0-64字符。
    **默认取值：**
    不涉及。
  --assistant_id
    optional    string    body    **参数解释：** 
    按 Assistant ID 过滤，仅返回指定 Assistant 关联的记录。Assistant ID 用于标识 AI 助手。
    **约束限制：** 
    不涉及。
    **取值范围：**
    长度0-64字符。
    **默认取值：**
    不涉及。
  --end_time
    optional    integer    body    **参数解释：** 
    按创建时间过滤的结束时间（毫秒时间戳，包含），仅返回创建时间小于等于此时间的记录。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    0-253402300799999
    **默认取值：** 
    0-253402300799999
  --memory_type
    optional    string    body    **参数解释：** 
    按记忆类型过滤。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    - memory
    - episode
    - reflection
    **默认取值：** 
    memory（一般记忆）用于存储一般的记忆信息；episode（事件记忆）用于存储特定事件；reflection（反思记忆）用于存储反思和总结。
  --min_score
    optional    number    body    **参数解释：** 
    最小向量相似度分数阈值（基于 OpenSearch 向量检索分数过滤，Rerank 前生效）。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    0.0-1.0
    **默认取值：** 
    不涉及。
  --query
    optional    string    body    **参数解释：**
    查询文本（可选，不传时仅按过滤条件检索）。
    **约束限制：**
    不涉及。
    **取值范围：**
    长度1-2000字符。
    **默认取值：**
    不涉及。
  --session_id
    optional    string    body    **参数解释：** 
    按 Session ID 过滤，仅返回指定 Session 关联的记录。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    长度36-36字符。
    **默认取值：** 
    不涉及。
  --start_time
    optional    integer    body    **参数解释：** 
    按创建时间过滤的起始时间（毫秒时间戳，包含），仅返回创建时间大于等于此时间的记录。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    0-253402300799999
    **默认取值：** 
    0-253402300799999
  --strategy_id
    optional    string    body    **参数解释：** 
    按策略实例 ID 过滤，仅返回指定策略实例关联的记录。策略实例 ID 可通过查询策略接口获取。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    长度36-36字符。
    **默认取值：** 
    不涉及。
  --strategy_type
    optional    string    body    **参数解释：**
    按策略类型过滤。semantic（语义记忆）用于存储语义化的信息；summary（摘要记忆）用于对话总结；user_preference（用户偏好）用于存储用户偏好设置；episodic（事件记忆）用于存储特定事件；event（事件记忆）与episodic相同，用于存储特定事件；custom（自定义记忆）用于用户自定义的记忆类型。
    **约束限制：**
    不涉及。
    **取值范围：**
    - semantic
    - summary
    - user_preference
    - episodic
    - event
    - custom
    **默认取值：**
    不涉及。
  --top_k
    optional    integer    body    **参数解释：**
    返回相似度最高的前 K 个结果，用于控制检索返回数量。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-100
    **默认取值：**
    10
```

## 请求示例

1. 执行 `hcloud AgentArts SearchCoreSpaceMemories --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts SearchCoreSpaceMemories --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "actor_id": "value",
    "assistant_id": "value",
    "end_time": 1,
    "memory_type": "value",
    "min_score": 1,
    "query": "value",
    "session_id": "value",
    "start_time": 1,
    "strategy_id": "value",
    "strategy_type": "value",
    "top_k": 1
  },
  "path": {
    "space_id": "value"
  }
}
```

```bash
hcloud AgentArts SearchCoreSpaceMemories --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  body.results.[N].record.id
    string    **参数解释：** 
    记忆记录 ID，唯一标识一条记忆记录，创建记忆时由系统自动生成。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.space_id
    string    **参数解释：** 
    所属 Space ID，标识该记录所属的记忆库。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.strategy_id
    string    **参数解释：** 
    来源策略 ID，标识该记忆记录由哪个策略生成，可通过查询策略接口获取。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.strategy_type
    string    **参数解释：** 
    策略类型，决定记忆的存储和使用方式。
    **取值范围：** 
    semantic（语义记忆）用于存储语义化的信息；summary（摘要记忆）用于对话总结；user_preference（用户偏好）用于存储用户偏好设置；episodic（事件记忆）用于存储特定事件；event（事件记忆）与episodic相同，用于存储特定事件；custom（自定义记忆）用于用户自定义的记忆类型。
    **默认取值：**
    不涉及。
  body.results.[N].record.actor_id
    string    **参数解释：** 
    归属 Actor ID，标识该记忆记录所属的 Actor，实现 Actor 级记忆隔离。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.assistant_id
    string    **参数解释：** 
    归属 Assistant ID，标识该记录所属的 AI 助手。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.session_id
    string    **参数解释：** 
    来源会话 ID，标识该记忆记录关联的会话，实现 Session 级记忆隔离。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.content
    string    **参数解释：** 
    记忆内容，存储具体的记忆信息文本，如用户偏好、重要事实等。
    **取值范围：**
    1-10000 字符。
    **默认取值：**
    不涉及。
  body.results.[N].record.memory_type
    string    **参数解释：** 
    记忆类型，标识记忆的存储形式。
    **取值范围：**
    memory（一般记忆）用于存储一般的记忆信息；episode（事件记忆）用于存储特定事件；reflection（反思记忆）用于存储反思和总结。
  body.results.[N].record.isolation_level
    string    **参数解释：** 
    记忆隔离级别，控制记忆的可见范围。
    **取值范围：** 
    actor（Actor 隔离）记忆只能在 Actor 内部共享；session（Session 隔离）记忆只能在 Session 内部共享。
    不涉及。
  body.results.[N].record.created_at
    string    **参数解释：** 
    记录的创建时间，由系统自动生成，格式为 ISO 8601。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].record.updated_at
    string    **参数解释：** 
    记录的最近更新时间，由系统自动更新，格式为 ISO 8601。
    **取值范围：** 
    不涉及。
    **默认取值：**
    不涉及。
  body.results.[N].score
    number    **参数解释：** 
    相似度分数（0.0-1.0）。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    0.0-1.0
    **默认取值：** 
    0.0-1.0
  body.query
    string    **参数解释：** 
    原始查询文本，与请求中的 query 参数一致。
    **约束限制：** 
    不涉及。
    **取值范围：**
    长度0-2000字符。
    **默认取值：**
    0-2000 字符。
  body.total
    integer    **参数解释：** 
    符合条件的搜索结果总数，用于计算总页数。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    0-2147483647
    **默认取值：** 
    0-2147483647
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "query": "string",
    "results": [
      {
        "record": {
          "actor_id": "string",
          "assistant_id": "string",
          "content": "string",
          "created_at": "string",
          "id": "string",
          "isolation_level": "actor",
          "memory_type": "memory",
          "session_id": "string",
          "space_id": "string",
          "strategy_id": "string",
          "strategy_type": "semantic",
          "updated_at": "string"
        },
        "score": 0
      }
    ],
    "total": 0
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
