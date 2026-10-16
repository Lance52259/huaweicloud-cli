# CreateCoreSpace

创建新的记忆库，用于存放某一类业务的短长期记忆数据，包括访问方式、抽取策略、密钥绑定等相关配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/spaces`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --api_key_id
    required    string    body    **参数解释：** 
    空间访问Key。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    由英文字母、数字、"-"组成的字符串。
    **默认取值：**
    不涉及。
  --message_ttl_hours
    required    integer    body    **参数解释：**
    过期时间（小时）。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-8760 h。
    **默认取值：**
    168。
  --name
    required    string    body    **参数解释：**
    空间名称。
    **约束限制：**
    仅支持字母、数字和中划线。
    **取值范围：**
    长度1-48字符。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    **参数解释：** 
    空间描述。
    **约束限制：** 
    不涉及。
    **取值范围：** 
    不超过1000个字符。
    **默认取值：**
    不涉及。
  --encryption_config.key_id
    optional    string    body    **参数解释：**
    KMS 密钥 ID。
    **取值范围：**
    不涉及。
  --memory_extract_idle_seconds
    optional    integer    body    **参数解释：**
    触发记忆抽取的空闲时间（秒)。
    **约束限制：**
    不涉及。
    **取值范围：**
    10-86400 s。
    **默认取值：**
    不涉及。
  --memory_extract_max_messages
    optional    integer    body    **参数解释：**
    触发记忆抽取最大累计message数。
    **约束限制：**
    不涉及。
    **取值范围：**
    3-10000 条。
    **默认取值：**
    不涉及。
  --memory_extract_max_tokens
    optional    integer    body    **参数解释：**
    触发记忆抽取最大累计token数。
    **约束限制：**
    不涉及。
    **取值范围：**
    1000-1073741824 tokens。
    **默认取值：**
    不涉及。
  --memory_strategies_builtin.[N]
    optional    array<string>    body    **参数解释：**
    内置策略类型列表，与memory_strategies_customized至少选填一项。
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
  --memory_strategies_customized.[N].name
    optional    string    body    **参数解释：** 
    策略名。
    **约束限制：** 
    仅支持字母、数字和中划线。
    **取值范围：** 
    长度1-48字符。
    **默认取值：**
    不涉及。
  --memory_strategies_customized.[N].steps.[N].instruction
    optional    string    body    **参数解释：**
    步骤指令（Prompt 模板）。
    **约束限制：**
    长度不超过50000字符。
    **取值范围：**
    长度0-50000字符。
    **默认取值：**
    不传使用默认模板。
  --memory_strategies_customized.[N].steps.[N].step_order
    optional    integer    body    **参数解释：**
    步骤执行顺序，从 1 开始。
    **约束限制：**
    不涉及。
    **取值范围：**
    1-20
    **默认取值：**
    不涉及。
  --memory_strategies_customized.[N].type
    optional    string    body    **参数解释：**
    策略类型，决定记忆的存储和使用方式。
    **约束限制：**
    不涉及。
    **取值范围：**
    *semantic*: 语义记忆
    *summary*: 摘要记忆
    *user_preference*: 用户偏好
    *episodic*: 情景记忆
    **默认取值：**
    不涉及。
  --network_access.private_access_config.enable
    optional    boolean    body    **参数解释：**
    是否开启内网访问。
    **取值范围：**
    - true: 开启内网访问
    - false: 关闭内网访问
  --network_access.private_access_config.subnet_id
    optional    string    body    **参数解释：**
    租户子网 ID，获取方式：[查询子网列表](https://support.huaweicloud.com/api-vpc/vpc_subnet01_0003.html)。
    **取值范围：**
    不涉及。
  --network_access.private_access_config.vpc_id
    optional    string    body    **参数解释：**
    租户 VPC ID，获取方式：[查询VPC列表](https://support.huaweicloud.com/api-vpc/vpc_apiv3_0003.html)。
    **取值范围：**
    不涉及。
  --network_access.public_access_enable
    optional    boolean    body    **参数解释：**
    是否开启公网访问。
    **约束限制：**
    不涉及。
    **取值范围：**
    - true: 开启公网访问
    - false: 关闭公网访问
    **默认取值：**
    false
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

1. 执行 `hcloud AgentArts CreateCoreSpace --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateCoreSpace --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_key_id": "value",
    "description": "value",
    "encryption_config": {
      "key_id": "value"
    },
    "memory_extract_idle_seconds": 1,
    "memory_extract_max_messages": 1,
    "memory_extract_max_tokens": 1,
    "memory_strategies_builtin": [
      {}
    ],
    "memory_strategies_customized": [
      {
        "name": "value",
        "steps": [
          {
            "instruction": "value",
            "step_order": 1
          }
        ],
        "type": "value"
      }
    ],
    "message_ttl_hours": 1,
    "name": "value",
    "network_access": {
      "private_access_config": {
        "enable": true,
        "subnet_id": "value",
        "vpc_id": "value"
      },
      "public_access_enable": true
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  }
}
```

```bash
hcloud AgentArts CreateCoreSpace --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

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

### 成功响应示例（HTTP 201）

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
