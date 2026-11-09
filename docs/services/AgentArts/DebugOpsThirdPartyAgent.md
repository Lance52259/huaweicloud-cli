# DebugOpsThirdPartyAgent

该接口用于调试三方托管智能体或智能体运行时，向Agent发送测试请求，验证调用配置的正确性。调试成功后，配置自动保存至数据库并记录调试状态。三方智能体的身份信息（ID、名称）从可观测服务获取，调用参数（API地址、鉴权、请求参数、响应模式等）由评估服务管理并持久化存储。
适用场景：
- 配置验证：在创建评估任务前，验证三方智能体或智能体运行时的调用配置是否正确。
- 连通性测试：测试Agent是否可正常访问和响应。
- 配置保存：调试成功后自动保存配置，后续创建评估任务时可直接引用。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/ops/third-party-agents/{{agent_id}}/debug`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
  --response_config.type
    required    string    body    **参数解释：**
    响应类型。
    **约束限制：**
    枚举值。
    **取值范围：**
    STREAM（流式输出）、NON_STREAM（非流式输出）。
    **默认取值：**
    NON_STREAM。
  --type
    required    string    body    **参数解释：**
    调试对象类型，用于区分三方托管智能体和智能体运行时。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    - third_party_agent：三方托管智能体，需配置auth_config
    - agent_runtime：智能体运行时，平台内部调用无需auth_config
    **默认取值：**
    不涉及。
  --agent_name
    optional    string    body    **参数解释：**
    三方智能体的名称。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.body.content
    optional    string    body    **参数解释：**
    请求Body模板内容，支持使用{{变量名}}占位符，运行时会替换为实际值。
    **约束限制：**
    最大长度10000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.headers.[N].description
    optional    string    body    **参数解释：**
    参数描述，用于说明该参数的用途。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.headers.[N].key
    optional    string    body    **参数解释：**
    参数名。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.headers.[N].value
    optional    string    body    **参数解释：**
    参数值，支持使用{{变量名}}占位符。
    **约束限制：**
    最大长度2000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.query_params.[N].description
    optional    string    body    **参数解释：**
    参数描述，用于说明该参数的用途。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.query_params.[N].key
    optional    string    body    **参数解释：**
    参数名。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.query_params.[N].value
    optional    string    body    **参数解释：**
    参数值，支持使用{{变量名}}占位符。
    **约束限制：**
    最大长度2000字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --api_config.url
    optional    string    body    **参数解释：**
    三方智能体的API访问地址。
    **约束限制：**
    仅支持HTTP/HTTPS协议。
    **取值范围：**
    由英文字母、数字、特殊字符(:/.-?&=%_)组成的字符串，长度为1~2048个字符。
    **默认取值：**
    不涉及。
  --auth_config.api_key
    optional    string    body    **参数解释：**
    API Key值，当type为API_KEY时必填。
    **约束限制：**
    字符串类型，最大长度500。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --auth_config.api_key_name
    optional    string    body    **参数解释：**
    API Key参数名，当type为API_KEY时必填。
    **约束限制：**
    不涉及。
    **取值范围：**
    由英文字母、数字、点(.)、连字符(-)及下划线(_)组成的字符串，长度为1~100个字符。
    **默认取值：**
    不涉及。
  --auth_config.api_key_position
    optional    string    body    **参数解释：**
    API Key传递位置，当type为API_KEY时必填。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    - HEADER：放在HTTP请求Header中
    - QUERY：放在HTTP请求Query参数中
    **默认取值：**
    HEADER。
  --auth_config.type
    optional    string    body    **参数解释：**
    鉴权类型。
    **约束限制：**
    必须为枚举值之一。
    **取值范围：**
    - API_KEY：API Key鉴权
    - NONE：无需鉴权
    **默认取值：**
    NONE。
  --description
    optional    string    body    **参数解释：**
    智能体的描述信息。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.non_stream_config.output_key
    optional    string    body    **参数解释：**
    响应体中Agent输出内容的字段路径，支持多级路径（如data.choices[0].message.content）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.end_condition.key
    optional    string    body    **参数解释：**
    data JSON字符串中用于匹配筛选的字段路径，支持多级路径（如aa.bb.cc）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.end_condition.value
    optional    string    body    **参数解释：**
    key对应字段的期望值，当data中该字段值等于value时，视为匹配成功。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.end_event_type
    optional    string    body    **参数解释：**
    标识流式输出结束的SSE事件类型。不填则仅通过end_condition判断流结束。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.event_type
    optional    string    body    **参数解释：**
    需要匹配的SSE事件类型，用于识别Agent输出事件。不填则匹配所有事件类型。
    **约束限制：**
    最大长度100字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.match_condition.key
    optional    string    body    **参数解释：**
    data JSON字符串中用于匹配筛选的字段路径，支持多级路径（如aa.bb.cc）。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.match_condition.value
    optional    string    body    **参数解释：**
    key对应字段的期望值，当data中该字段值等于value时，视为匹配成功。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --response_config.stream_config.output_key
    optional    string    body    **参数解释：**
    目标数据中Agent输出内容的字段路径，支持多级路径（如aa.bb.cc）。仅当match_condition匹配成功时，从该条数据中提取output_key对应的值作为Agent输出。
    **约束限制：**
    最大长度200字符。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --runtime_id
    optional    string    body    **参数解释：**
    智能体运行时ID，type为agent_runtime时必填。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --timeout
    optional    integer    body    **参数解释：**
    单次调用超时时间（秒）。
    **约束限制：**
    整数类型，范围5到600。
    **取值范围：**
    5-600。
    **默认取值：**
    60。
  --variables.{*}
    optional    string    body    **参数解释：**
    自定义变量键值对，将替换API配置中的{{变量名}}占位符。例如API配置Body中使用{{input}}，则variables中传入input变量即可。
    **约束限制：**
    键和值均为字符串类型，最多支持20个变量。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud AgentArts DebugOpsThirdPartyAgent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts DebugOpsThirdPartyAgent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "agent_name": "string",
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
    "auth_config": {
      "api_key": "string",
      "api_key_name": "string",
      "api_key_position": "HEADER",
      "type": "API_KEY"
    },
    "description": "string",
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
    "runtime_id": "string",
    "timeout": 0,
    "type": "third_party_agent",
    "variables": {
      "{*}": "value"
    }
  },
  "path": {
    "agent_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentArts DebugOpsThirdPartyAgent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  status_code
    integer    **参数解释：**
    HTTP响应状态码。
    **取值范围：**
    不涉及。
  response_time
    integer    **参数解释：**
    响应时间，单位毫秒。
    **取值范围：**
    不涉及。
  output
    string    **参数解释：**
    提取后的Agent输出内容。
    **取值范围：**
    不涉及。
  raw_response
    string    **参数解释：**
    原始响应内容。
    **取值范围：**
    不涉及。
  error_message
    string    **参数解释：**
    错误信息，调用失败时返回。
    **取值范围：**
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_message": "string",
  "output": "string",
  "raw_response": "string",
  "response_time": 0,
  "status_code": 0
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
