# ListOpsThirdPartyAgents

该接口用于分页获取三方托管智能体和智能体运行时的配置列表，包含基本信息和调试状态。
适用场景：
- 列表查询：查看租户下所有已配置的三方智能体和智能体运行时。
- 筛选查询：按类型（third_party_agent/agent_runtime）筛选。
- 确认调试状态：查看各智能体的调试状态，确认是否可用于创建评估任务。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/ops/third-party-agents`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --type
    required    string    query    -
  --agent_name
    optional    string    query    -
  --agent_type
    optional    string    query    -
```

## 请求示例

```bash
hcloud AgentArts ListOpsThirdPartyAgents --cli-profile=profileName --type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释：**
    满足查询条件的三方智能体总数。
    **取值范围：**
    不涉及。
  items.[N].agent_id
    string    **参数解释：**
    三方智能体/智能体运行时ID。
    **取值范围：**
    不涉及。
  items.[N].agent_name
    string    **参数解释：**
    三方智能体/智能体运行时名称。
    **取值范围：**
    不涉及。
  items.[N].type
    string    **参数解释：**
    调试对象类型。
    **取值范围：**
    - third_party_agent：三方托管智能体
    - agent_runtime：智能体运行时
  items.[N].agent_type
    string    **参数解释：**
    智能体类型。
    **取值范围：**
    - workflow：工作流
    - agent：智能体
    - multiagents：多智能体
  items.[N].debug_status
    string    **参数解释：**
    调试状态。
    **取值范围：**
    - NOT_DEBUGGED：未配置
    - SUCCESS：调试成功
    - FAILED：调试失败
  items.[N].deleted
    integer    **参数解释：**
    三方智能体是否已在可观测服务中被删除。
    **取值范围：**
    - 0：未删除
    - 1：已删除，不可用于创建新的评估任务
  items.[N].create_time
    string    **参数解释：**
    配置创建时间。时间格式为yyyy-MM-ddTHH:mm:ssZ，示例：2024-01-01T12:00:00Z。
  items.[N].source
    string    **参数解释：**
    智能体来源。
  items.[N].name
    string    **参数解释：**
    智能体名称（可观测服务返回）。
  items.[N].description
    string    **参数解释：**
    三方智能体配置描述。
  items.[N].total_token
    integer    **参数解释：**
    累计Token消耗。
  items.[N].avg_request_count
    number    **参数解释：**
    平均请求次数。
  items.[N].avg_duration_time
    number    **参数解释：**
    平均响应耗时。
  items.[N].avg_fail_count
    number    **参数解释：**
    平均失败次数。
  items.[N].apm_app_id
    string    **参数解释：**
    APM 应用ID。
  items.[N].aom_prom_id
    string    **参数解释：**
    AOM Prometheus ID。
  items.[N].lts_group_id
    string    **参数解释：**
    LTS 日志组ID。
  items.[N].lts_stream_id
    string    **参数解释：**
    LTS 日志流ID。
  items.[N].lts_label_name
    string    **参数解释：**
    LTS 标签名称。
  items.[N].apm_exporter_endpoint
    string    **参数解释：**
    APM Exporter 端点。
  items.[N].aom_exporter_endpoint
    string    **参数解释：**
    AOM Exporter 端点。
  items.[N].lts_exporter_endpoint
    string    **参数解释：**
    LTS Exporter 端点。
  items.[N].api_config.url
    string    **参数解释：**
    三方智能体的API访问地址。
    **约束限制：**
    仅支持HTTP/HTTPS协议。
    **取值范围：**
    由英文字母、数字、特殊字符(:/.-?&=%_)组成的字符串，长度为1~2048个字符。
    **默认取值：**
    不涉及。
  items.[N].api_config.headers.[N].key
    string    **参数解释：**
    参数名。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].api_config.headers.[N].value
    string    **参数解释：**
    参数值，支持使用{{变量名}}占位符。
    **约束限制：**
    最大长度2000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].api_config.headers.[N].description
    string    **参数解释：**
    参数描述，用于说明该参数的用途。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].api_config.query_params.[N].key
    string    **参数解释：**
    参数名。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].api_config.query_params.[N].value
    string    **参数解释：**
    参数值，支持使用{{变量名}}占位符。
    **约束限制：**
    最大长度2000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].api_config.query_params.[N].description
    string    **参数解释：**
    参数描述，用于说明该参数的用途。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].api_config.body.content
    string    **参数解释：**
    请求Body模板内容，支持使用{{变量名}}占位符，运行时会替换为实际值。
    **约束限制：**
    最大长度10000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.type
    string    **参数解释：**
    响应类型。
    **约束限制：**
    枚举值。
    **取值范围：**
    STREAM（流式输出）、NON_STREAM（非流式输出）。
    **默认取值：**
    NON_STREAM。
  items.[N].response_config.stream_config.event_type
    string    **参数解释：**
    需要匹配的SSE事件类型，用于识别Agent输出事件。不填则匹配所有事件类型。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.stream_config.match_condition.key
    string    **参数解释：**
    data JSON字符串中用于匹配筛选的字段路径，支持多级路径（如aa.bb.cc）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.stream_config.match_condition.value
    string    **参数解释：**
    key对应字段的期望值，当data中该字段值等于value时，视为匹配成功。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.stream_config.output_key
    string    **参数解释：**
    目标数据中Agent输出内容的字段路径，支持多级路径（如aa.bb.cc）。仅当match_condition匹配成功时，从该条数据中提取output_key对应的值作为Agent输出。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.stream_config.end_condition.key
    string    **参数解释：**
    data JSON字符串中用于匹配筛选的字段路径，支持多级路径（如aa.bb.cc）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.stream_config.end_condition.value
    string    **参数解释：**
    key对应字段的期望值，当data中该字段值等于value时，视为匹配成功。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.stream_config.end_event_type
    string    **参数解释：**
    标识流式输出结束的SSE事件类型。不填则仅通过end_condition判断流结束。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].response_config.non_stream_config.output_key
    string    **参数解释：**
    响应体中Agent输出内容的字段路径，支持多级路径（如data.choices[0].message.content）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  items.[N].timeout
    integer    **参数解释：**
    单次调用超时时间（秒）。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "items": [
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
      "avg_duration_time": 0,
      "avg_fail_count": 0,
      "avg_request_count": 0,
      "create_time": "string",
      "debug_status": "NOT_DEBUGGED",
      "deleted": 0,
      "description": "string",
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
  ],
  "total": 0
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
