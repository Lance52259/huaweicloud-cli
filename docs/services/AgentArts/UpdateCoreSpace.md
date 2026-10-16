# UpdateCoreSpace

更新记忆库相关配置，涉及名称、策略等。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/spaces/{{space_id}}`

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
  --description
    optional    string    body    **参数解释：** 
    记忆库描述。
    **约束限制：** 
    不涉及。
    **取值范围：**
    不超过1000长度的字符串。
    **默认取值：**
    不涉及。
  --memory_extract_enabled
    optional    boolean    body    **参数解释：**
    是否开启记忆抽取。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 开启记忆抽取
    - false: 关闭记忆抽取
    **默认取值：**
    不涉及。
  --memory_extract_idle_seconds
    optional    integer    body    **参数解释：**
     触发记忆抽取空闲时间（秒）。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    10-86400（24小时）
    **默认取值：**
    不涉及。
  --memory_extract_max_messages
    optional    integer    body    **参数解释：** 
    触发记忆抽取最大累计 message 数。
    **约束限制：** 
    不涉及。
    **取值范围：**
    3-10000
    **默认取值：**
    不涉及。
  --memory_extract_max_tokens
    optional    integer    body    **参数解释：**
    触发记忆抽取最大累计 token 数。
    **约束限制：**
    不涉及。
    **取值范围：**
    1000-1073741824
    **默认取值：**
    不涉及。
  --memory_strategies_builtin.[N]
    optional    array<string>    body    **参数解释：**
    内置策略类型列表。
    当前包含 4 种内置策略：
    - **semantic**：语义记忆提取（extraction → consolidation）
    - **user_preference**：用户偏好提取（extraction → consolidation）
    - **summary**：会话摘要生成（consolidation）
    - **episodic**：情景记忆提取（extraction → consolidation → reflection）  
    **约束限制：**
    数组长度0-10个。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --message_ttl_hours
    optional    integer    body    **参数解释：**
    Message过期时间（小时）。
    **约束限制：**
    最大8760个小时（365天）。
    **取值范围：**
    1-8760
    **默认取值：**
    不涉及。
  --name
    optional    string    body    **参数解释：** 
    记忆库名称。
    **约束限制：** 
    支持字母、数字和中划线。
    **取值范围：** 
    长度1-48字符。
    **默认取值：**
    不涉及。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签key。
    **取值范围：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签value。
    **取值范围：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts UpdateCoreSpace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCoreSpace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "memory_extract_enabled": true,
    "memory_extract_idle_seconds": 1,
    "memory_extract_max_messages": 1,
    "memory_extract_max_tokens": 1,
    "memory_strategies_builtin": [
      {}
    ],
    "message_ttl_hours": 1,
    "name": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "space_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateCoreSpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  body.id
    string    **参数解释：**
    记忆库 ID，唯一标识一个记忆库，可通过"创建Space"接口获取。
    **取值范围：**
    不涉及。
  body.name
    string    **参数解释：**
    记忆库名称。
    **取值范围：**
    不涉及。
  body.description
    string    **参数解释：**
    记忆库描述。
    **取值范围：**
    不涉及。
  body.message_ttl_hours
    integer    **参数解释：**
    短期记忆过期时间（小时）。
    **取值范围：**
    不涉及。
  body.memory_extract_enabled
    boolean    **参数解释：**
    是否开启长期记忆抽取。
    **取值范围：**
    - true: 已开启
    - false: 未开启
  body.memory_extract_idle_seconds
    integer    **参数解释：**
    长期记忆抽取空闲时间（秒）。
    **取值范围：**
    不涉及。
  body.memory_extract_max_tokens
    integer    **参数解释：**
    长期记忆抽取最大累计 token 数。
    **取值范围：**
    不涉及。
  body.memory_extract_max_messages
    integer    **参数解释：**
    长期记忆抽取最大累计 message 数。
    **取值范围：**
    不涉及。
  body.memory_strategies_builtin.[N].id
    string    **参数解释：**
    策略 ID，唯一标识一个记忆策略。
    **取值范围：**
    不涉及。
  body.memory_strategies_builtin.[N].name
    string    **参数解释：**
    策略名称，用于标识和区分不同的记忆策略。
    **取值范围：**
    不涉及。
  body.memory_strategies_builtin.[N].type
    string    **参数解释：**
    策略名称，用于标识和区分不同的记忆策略。
    - **semantic**：语义记忆提取（extraction → consolidation）
    - **user_preference**：用户偏好提取（extraction → consolidation）
    - **summary**：会话摘要生成（consolidation）
    - **episodic**：情景记忆提取（extraction → consolidation → reflection）
    **取值范围：**
    不涉及。
  body.memory_strategies_builtin.[N].steps.[N].step_order
    integer    **参数解释：**
    步骤执行顺序（从 1 开始）。
    **取值范围：**
    不涉及。
  body.memory_strategies_builtin.[N].steps.[N].step_type
    string    **参数解释：**
    步骤类型，决定记忆策略中该步骤的执行逻辑。
    **取值范围：**
    - extraction: 提取
    - consolidation: 合并
    - reflection: 反思
  body.memory_strategies_builtin.[N].steps.[N].isolation_level
    string    **参数解释：**
    隔离级别。
    **取值范围：**
    - actor: 按用户隔离记忆
    - session: 按会话隔离
    - null: step_type=extraction时，isolation_level=null
  body.memory_strategies_builtin.[N].steps.[N].instruction
    string    **参数解释：**
    步骤指令（Prompt 模板）。
    **取值范围：**
    不涉及。
  body.memory_strategies_builtin.[N].steps.[N].output_schema
    string    **参数解释：**
    输出格式模板。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].id
    string    **参数解释：**
    策略 ID。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].name
    string    **参数解释：**
    策略名称。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].type
    string    **参数解释：**
    策略类型。
    当前包含 4 种内置策略：
    - **semantic**：语义记忆提取（extraction → consolidation）
    - **user_preference**：用户偏好提取（extraction → consolidation）
    - **summary**：会话摘要生成（consolidation）
    - **episodic**：情景记忆提取（extraction → consolidation → reflection）       
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].origin_type
    string    **参数解释：**
    策略来源类型。
    **取值范围：**
    - builtin: 系统内置
    - user: 用户自定义
  body.memory_strategies_customized.[N].steps.[N].id
    string    **参数解释：**
    步骤 ID。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].steps.[N].step_order
    integer    **参数解释：**
    步骤执行顺序。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].steps.[N].step_type
    string    **参数解释：**
    步骤类型。
    **取值范围：**
    - extraction: 提取
    - consolidation: 合并
    - reflection: 反思
  body.memory_strategies_customized.[N].steps.[N].isolation_level
    string    **参数解释：**
    隔离级别。
    **取值范围：**
    - actor: 按用户隔离
    - session: 按会话隔离
    - null: step_type=extraction时，isolation_level=null
  body.memory_strategies_customized.[N].steps.[N].instruction
    string    **参数解释：**
    步骤指令。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].steps.[N].output_schema
    string    **参数解释：**
    输出格式模板。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].steps.[N].enabled
    boolean    **参数解释：**
    是否启用。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].steps.[N].created_at
    string    **参数解释：**
    创建时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].steps.[N].updated_at
    string    **参数解释：**
    更新时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].created_at
    string    **参数解释：**
    创建时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.memory_strategies_customized.[N].updated_at
    string    **参数解释：**
    更新时间，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.vpc_id
    string    **参数解释：**
    租户 VPC ID，获取方式：[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)。
    **取值范围：**
    不涉及。
  body.subnet_id
    string    **参数解释：**
    租户子网 ID，获取方式：[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
    **取值范围：**
    不涉及。
  body.private_access.domain_name
    string    **参数解释：**
    访问域名。
    **取值范围：**
    不涉及。
  body.private_access.ip
    string    **参数解释：**
    IP 地址。
    **取值范围：**
    不涉及。
  body.public_access.domain_name
    string    **参数解释：**
    访问域名。
    **取值范围：**
    不涉及。
  body.public_access.ip
    string    **参数解释：**
    IP 地址。
    **取值范围：**
    不涉及。
  body.api_key.id
    string    **参数解释：**
    API Key ID。
    **取值范围：**
    不涉及。
  body.api_key.masked_key
    string    **参数解释：**
    脱敏后的 API Key。
    **取值范围：**
    不涉及。
  body.encryption_config.key_id
    string    **参数解释：**
    KMS 密钥 ID。
    **取值范围：**
    不涉及。
  body.tags.[N].key
    string    **参数解释：**
    标签key。
    **取值范围：**
    不涉及。
  body.tags.[N].value
    string    **参数解释：**
    标签value。
    **取值范围：**
    不涉及。
  body.status
    string    **参数解释：**
    Space 状态。
    **取值范围：**
    - creating: 创建中
    - running: 运行中
    - deleted: 已删除
    - create_failed: 创建失败
  body.created_at
    string    **参数解释：**
    记录的创建时间，由系统自动生成，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
  body.updated_at
    string    **参数解释：**
    记录的最近更新时间，由系统自动更新，格式为 ISO 8601（YYYY-MM-DDTHH:mm:ssZ）。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "body": {
    "api_key": {
      "id": "string",
      "masked_key": "string"
    },
    "created_at": "string",
    "description": "string",
    "encryption_config": {
      "key_id": "string"
    },
    "id": "string",
    "memory_extract_enabled": true,
    "memory_extract_idle_seconds": 0,
    "memory_extract_max_messages": 0,
    "memory_extract_max_tokens": 0,
    "memory_strategies_builtin": [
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
    "memory_strategies_customized": [
      {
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
    ],
    "message_ttl_hours": 0,
    "name": "string",
    "private_access": {
      "domain_name": "string",
      "ip": "string"
    },
    "public_access": {
      "domain_name": "string",
      "ip": "string"
    },
    "status": "creating",
    "subnet_id": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "string",
    "vpc_id": "string"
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
