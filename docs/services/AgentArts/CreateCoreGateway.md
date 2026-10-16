# CreateCoreGateway

使用指定配置创建一个新的网关。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/core/gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_name
    required    string    body    委托名称。
  --authorizer_type
    required    string    body    授权器类型。
  --name
    required    string    body    网关名称。
  --protocol_type
    required    string    body    网关协议类型。
  --agent_gateway_id
    optional    string    body    AgentGateway ID。
  --authorizer_configuration.custom_jwt_authorizer.allowed_audience.[N]
    optional    array<string>    body    允许的 JWT 受众列表。
  --authorizer_configuration.custom_jwt_authorizer.allowed_clients.[N]
    optional    array<string>    body    允许的客户端 ID 列表。
  --authorizer_configuration.custom_jwt_authorizer.allowed_scopes.[N]
    optional    array<string>    body    允许的 JWT 作用域列表。
  --authorizer_configuration.custom_jwt_authorizer.custom_claims.[N].authorizing_claim_match_value.match_operator
    optional    string    body    匹配操作符。
  --authorizer_configuration.custom_jwt_authorizer.custom_claims.[N].authorizing_claim_match_value.match_value.match_value_string
    optional    string    body    单个匹配值。
  --authorizer_configuration.custom_jwt_authorizer.custom_claims.[N].authorizing_claim_match_value.match_value.match_value_string_list.[N]
    optional    array<string>    body    匹配值列表。
  --authorizer_configuration.custom_jwt_authorizer.custom_claims.[N].inbound_token_claim_name
    optional    string    body    声明名称。
  --authorizer_configuration.custom_jwt_authorizer.custom_claims.[N].inbound_token_claim_value_type
    optional    string    body    入站令牌声明值类型。
  --authorizer_configuration.custom_jwt_authorizer.discovery_url
    optional    string    body    JWT 发现 URL。
  --authorizer_configuration.key_auth.api_keys.[N].api_key
    optional    string    body    API 密钥值。
  --authorizer_configuration.key_auth.api_keys.[N].api_key_name
    optional    string    body    API 密钥的资源名称。
  --description
    optional    string    body    网关的详细描述。
  --log_delivery_configuration.enabled
    optional    boolean    body    是否启用日志上报。
  --outbound_network_configuration.network_mode
    optional    string    body    网络模式。
  --outbound_network_configuration.vpc_config.security_group_ids.[N]
    optional    array<string>    body    安全组ID列表。
  --outbound_network_configuration.vpc_config.subnet_id
    optional    string    body    子网ID。
  --outbound_network_configuration.vpc_config.vpc_id
    optional    string    body    VPC ID。
  --protocol_configuration.mcp.search_configuration.score_threshold
    optional    string    body    语义检索相似得分阈值。
  --protocol_configuration.mcp.search_configuration.search_type
    optional    string    body    搜索类型。
  --protocol_configuration.mcp.search_configuration.top_n
    optional    integer    body    语义检索返回的工具数量。
  --protocol_configuration.mcp.session_configuration.enabled
    optional    boolean    body    会话管理开关。
  --protocol_configuration.mcp.supported_versions.[N]
    optional    array<string>    body    MCP网关支持的协议版本列表。
  --tags.[N].key
    optional    string    body    **参数解释：**
    标签键。
    **约束限制：**
    key不能为空或者空字符串，不能为空格。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
    **默认取值：**
    不涉及。
  --tags.[N].value
    optional    string    body    **参数解释：**
    标签值。
    **约束限制：**
    value可以为空字符串。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
    **默认取值：**
    不涉及。
```

## 请求示例

1. 执行 `hcloud AgentArts CreateCoreGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts CreateCoreGateway --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_name": "value",
    "agent_gateway_id": "value",
    "authorizer_configuration": {
      "custom_jwt_authorizer": {
        "allowed_audience": [
          {}
        ],
        "allowed_clients": [
          {}
        ],
        "allowed_scopes": [
          {}
        ],
        "custom_claims": [
          {
            "authorizing_claim_match_value": {
              "match_operator": "value",
              "match_value": {
                "match_value_string": "value",
                "match_value_string_list": [
                  {}
                ]
              }
            },
            "inbound_token_claim_name": "value",
            "inbound_token_claim_value_type": "value"
          }
        ],
        "discovery_url": "value"
      },
      "key_auth": {
        "api_keys": [
          {
            "api_key": "value",
            "api_key_name": "value"
          }
        ]
      }
    },
    "authorizer_type": "value",
    "description": "value",
    "log_delivery_configuration": {
      "enabled": true
    },
    "name": "value",
    "outbound_network_configuration": {
      "network_mode": "value",
      "vpc_config": {
        "security_group_ids": [
          {}
        ],
        "subnet_id": "value",
        "vpc_id": "value"
      }
    },
    "protocol_configuration": {
      "mcp": {
        "search_configuration": {
          "score_threshold": "value",
          "search_type": "value",
          "top_n": 1
        },
        "session_configuration": {
          "enabled": true
        },
        "supported_versions": [
          {}
        ]
      }
    },
    "protocol_type": "value",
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
hcloud AgentArts CreateCoreGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 201）字段：

```text
  gateway_id
    string    网关的唯一标识符。
  name
    string    网关名称。
  description
    string    网关的详细描述。
  status
    string    网关的当前状态。
  protocol_type
    string    网关协议类型。
  protocol_configuration.mcp.search_configuration.search_type
    string    搜索类型。
  protocol_configuration.mcp.search_configuration.top_n
    integer    语义检索返回的工具数量。
  protocol_configuration.mcp.search_configuration.score_threshold
    string    语义检索相似得分阈值。
  protocol_configuration.mcp.supported_versions.[N]
    array<string>    MCP网关支持的协议版本列表。
  protocol_configuration.mcp.session_configuration.enabled
    boolean    会话管理开关。
  authorizer_type
    string    入站认证类型。
  agency_name
    string    委托名称。
  endpoint_url
    string    访问网关的 URL 端点。
  endpoint_urls.[N]
    array<string>    访问网关的URL列表。
  log_delivery_configuration.enabled
    boolean    是否启用日志。
  log_delivery_configuration.log_group_id
    string    LTS日志组ID。
  log_delivery_configuration.log_stream_id
    string    LTS日志流ID。
  workload_identity.urn
    string    工作负载标识的统一资源名称。
  agent_gateway_id
    string    AgentGateway ID。
  outbound_network_configuration.network_mode
    string    网络模式。
  outbound_network_configuration.vpc_config.vpc_id
    string    VPC ID。
  outbound_network_configuration.vpc_config.subnet_id
    string    子网ID。
  outbound_network_configuration.vpc_config.security_group_ids.[N]
    array<string>    安全组ID列表。
  tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  created_at
    string    网关创建时间戳。
  updated_at
    string    网关最后更新时间戳。
```

## 输出示例

### 成功响应示例（HTTP 201）

```json
{
  "agency_name": "string",
  "agent_gateway_id": "string",
  "authorizer_type": "custom_jwt",
  "created_at": "string",
  "description": "string",
  "endpoint_url": "string",
  "endpoint_urls": [
    "string"
  ],
  "gateway_id": "string",
  "log_delivery_configuration": {
    "enabled": true,
    "log_group_id": "string",
    "log_stream_id": "string"
  },
  "name": "string",
  "outbound_network_configuration": {
    "network_mode": "public",
    "vpc_config": {
      "security_group_ids": [
        "string"
      ],
      "subnet_id": "string",
      "vpc_id": "string"
    }
  },
  "protocol_configuration": {
    "mcp": {
      "search_configuration": {
        "score_threshold": "string",
        "search_type": "semantic",
        "top_n": 0
      },
      "session_configuration": {
        "enabled": true
      },
      "supported_versions": [
        "2025-03-26"
      ]
    }
  },
  "protocol_type": "mcp",
  "status": "active",
  "tags": [
    {
      "key": "Environment",
      "value": "production"
    }
  ],
  "updated_at": "string",
  "workload_identity": {
    "urn": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000000",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "AgentArts.02000000",
      "error_msg": "string",
      "error_reason": "string",
      "error_suggestion": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "error_code": "AgentArts.02000000",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000000",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
