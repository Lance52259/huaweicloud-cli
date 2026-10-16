# ShowOpsThirdPartyAgent

该接口用于获取三方托管智能体的配置信息，包含调用参数和调试状态。配置信息在调试接口调用成功后自动保存至数据库。
适用场景：
- 查看配置：查看三方智能体已保存的调用配置信息。
- 确认调试状态：确认三方智能体是否已调试通过，评估任务创建时需引用已调试通过的配置。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/third-party-agents/{{agent_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agent_id
    required    string    path    **参数解释：**
    合成任务的唯一标识符（ID），该参数用于在路径中指定特定的合成任务，以便执行查询、停止或删除等操作。获取方式：可通过创建合成任务接口返回的id获取，或通过查询合成任务列表接口获取。
    **约束限制：**
    不涉及。
    **取值范围：**
    1~36个字符，通常采用标准UUID格式。
    **默认取值：**
    不涉及。
  --type
    required    string    query    -
```

## 请求示例

```bash
hcloud AgentArts ShowOpsThirdPartyAgent --cli-profile=profileName --agent_id=value --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  agent_id
    string    **参数解释：**
    三方智能体ID（来自可观测服务）。
    **取值范围：**
    不涉及。
  agent_name
    string    **参数解释：**
    三方智能体名称（来自可观测服务）。
    **取值范围：**
    不涉及。
  description
    string    **参数解释：**
    三方智能体配置描述，用于说明配置用途。
    **约束限制：**
    最大长度500字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  type
    string    **参数解释：**
    调试对象类型，区分三方托管智能体和智能体运行时。
    **取值范围：**
    - third_party_agent：三方托管智能体
    - agent_runtime：智能体运行时
  agent_type
    string    **参数解释：**
    智能体类型。
    **取值范围：**
    - workflow：工作流
    - agent：智能体
    - multiagents：多智能体
  api_config.url
    string    **参数解释：**
    三方智能体的API访问地址。
    **约束限制：**
    仅支持HTTP/HTTPS协议。
    **取值范围：**
    由英文字母、数字、特殊字符(:/.-?&=%_)组成的字符串，长度为1~2048个字符。
    **默认取值：**
    不涉及。
  api_config.headers.[N].key
    string    **参数解释：**
    参数名。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  api_config.headers.[N].value
    string    **参数解释：**
    参数值，支持使用{{变量名}}占位符。
    **约束限制：**
    最大长度2000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  api_config.headers.[N].description
    string    **参数解释：**
    参数描述，用于说明该参数的用途。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  api_config.query_params.[N].key
    string    **参数解释：**
    参数名。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  api_config.query_params.[N].value
    string    **参数解释：**
    参数值，支持使用{{变量名}}占位符。
    **约束限制：**
    最大长度2000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  api_config.query_params.[N].description
    string    **参数解释：**
    参数描述，用于说明该参数的用途。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  api_config.body.content
    string    **参数解释：**
    请求Body模板内容，支持使用{{变量名}}占位符，运行时会替换为实际值。
    **约束限制：**
    最大长度10000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  auth_config.type
    string    **参数解释：**
    鉴权类型。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    - API_KEY：API Key鉴权
    - NONE：无需鉴权
    **默认取值：**
    NONE。
  auth_config.api_key
    string    **参数解释：**
    API Key值，当type为API_KEY时必填。
    **约束限制：**
    字符串类型，最大长度500。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  auth_config.api_key_position
    string    **参数解释：**
    API Key传递位置，当type为API_KEY时必填。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    - HEADER：放在HTTP请求Header中
    - QUERY：放在HTTP请求Query参数中
    **默认取值：**
    HEADER。
  auth_config.api_key_name
    string    **参数解释：**
    API Key参数名，当type为API_KEY时必填。
    **约束限制：**
    不涉及。
    **取值范围：**
    由英文字母、数字、点(.)、连字符(-)及下划线(_)组成的字符串，长度为1~100个字符。
    **默认取值：**
    不涉及。
  response_config.type
    string    **参数解释：**
    响应类型。
    **约束限制：**
    枚举值。
    **取值范围：**
    STREAM（流式输出）、NON_STREAM（非流式输出）。
    **默认取值：**
    NON_STREAM。
  response_config.stream_config.event_type
    string    **参数解释：**
    需要匹配的SSE事件类型，用于识别Agent输出事件。不填则匹配所有事件类型。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.stream_config.match_condition.key
    string    **参数解释：**
    data JSON字符串中用于匹配筛选的字段路径，支持多级路径（如aa.bb.cc）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.stream_config.match_condition.value
    string    **参数解释：**
    key对应字段的期望值，当data中该字段值等于value时，视为匹配成功。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.stream_config.output_key
    string    **参数解释：**
    目标数据中Agent输出内容的字段路径，支持多级路径（如aa.bb.cc）。仅当match_condition匹配成功时，从该条数据中提取output_key对应的值作为Agent输出。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.stream_config.end_condition.key
    string    **参数解释：**
    data JSON字符串中用于匹配筛选的字段路径，支持多级路径（如aa.bb.cc）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.stream_config.end_condition.value
    string    **参数解释：**
    key对应字段的期望值，当data中该字段值等于value时，视为匹配成功。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.stream_config.end_event_type
    string    **参数解释：**
    标识流式输出结束的SSE事件类型。不填则仅通过end_condition判断流结束。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  response_config.non_stream_config.output_key
    string    **参数解释：**
    响应体中Agent输出内容的字段路径，支持多级路径（如data.choices[0].message.content）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  timeout
    integer    **参数解释：**
    单次调用超时时间（秒）。
    **取值范围：**
    不涉及。
  debug_status
    string    **参数解释：**
    调试状态。
    **取值范围：**
    - NOT_DEBUGGED：未配置
    - SUCCESS：调试成功
    - FAILED：调试失败
  last_debug_time
    string    **参数解释：**
    最近一次调试时间。时间格式为yyyy-MM-ddTHH:mm:ssZ，示例：2024-01-01T12:00:00Z。
  last_debug_error
    string    **参数解释：**
    最近一次调试失败原因，仅debug_status为FAILED时有值。
    **取值范围：**
    不涉及。
  create_time
    string    **参数解释：**
    配置创建时间。时间格式为yyyy-MM-ddTHH:mm:ssZ，示例：2024-01-01T12:00:00Z。
  source
    string    **参数解释：**
    智能体来源。
  name
    string    **参数解释：**
    智能体名称（可观测服务返回）。
  total_token
    integer    **参数解释：**
    累计Token消耗。
  avg_request_count
    number    **参数解释：**
    平均请求次数。
  avg_duration_time
    number    **参数解释：**
    平均响应耗时。
  avg_fail_count
    number    **参数解释：**
    平均失败次数。
  apm_app_id
    string    **参数解释：**
    APM 应用ID。
  aom_prom_id
    string    **参数解释：**
    AOM Prometheus ID。
  lts_group_id
    string    **参数解释：**
    LTS 日志组ID。
  lts_stream_id
    string    **参数解释：**
    LTS 日志流ID。
  lts_label_name
    string    **参数解释：**
    LTS 标签名称。
  apm_exporter_endpoint
    string    **参数解释：**
    APM Exporter 端点。
  aom_exporter_endpoint
    string    **参数解释：**
    AOM Exporter 端点。
  lts_exporter_endpoint
    string    **参数解释：**
    LTS Exporter 端点。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "agent_id": "string",
  "agent_name": "string",
  "agent_type": "workflow",
  "aom_exporter_endpoint": "string",
  "aom_prom_id": "string",
  "api_config": {
    "body": {
      "content": "string"
    },
    "headers": [
      {
        "description": "string",
        "key": "string",
        "value": "string"
      }
    ],
    "query_params": [
      {
        "description": "string",
        "key": "string",
        "value": "string"
      }
    ],
    "url": "string"
  },
  "apm_app_id": "string",
  "apm_exporter_endpoint": "string",
  "auth_config": {
    "api_key": "string",
    "api_key_name": "string",
    "api_key_position": "HEADER",
    "type": "API_KEY"
  },
  "avg_duration_time": 0,
  "avg_fail_count": 0,
  "avg_request_count": 0,
  "create_time": "string",
  "debug_status": "NOT_DEBUGGED",
  "description": "string",
  "last_debug_error": "string",
  "last_debug_time": "string",
  "lts_exporter_endpoint": "string",
  "lts_group_id": "string",
  "lts_label_name": "string",
  "lts_stream_id": "string",
  "name": "string",
  "response_config": {
    "non_stream_config": {
      "output_key": "string"
    },
    "stream_config": {
      "end_condition": {
        "key": "string",
        "value": "string"
      },
      "end_event_type": "string",
      "event_type": "string",
      "match_condition": {
        "key": "string",
        "value": "string"
      },
      "output_key": "string"
    },
    "type": "STREAM"
  },
  "source": "string",
  "timeout": 0,
  "total_token": 0,
  "type": "third_party_agent"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "details": [
    {
      "error_code": "A.xxx",
      "error_msg": "A-xxxx"
    },
    {
      "error_code": "B.xxx",
      "error_msg": "B-xxxx"
    },
    {
      "error_code": "C.xxx",
      "error_msg": "C-xxxx"
    }
  ],
  "encoded_authorization_message": "xxxx",
  "error_code": "AgentArts.xxx",
  "error_msg": "AgentArts-xxxx"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
