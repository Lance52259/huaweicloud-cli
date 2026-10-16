# UpdateCoreGateway

使用新配置更新现有网关。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/gateways/{{gateway_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_id
    required    string    path    **参数解释：**
    网关ID，网关的唯一标识符。
    **约束限制：**
    长度固定为36字符，必须为UUID格式。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --description
    optional    string    body    更新后的网关描述。
  --log_delivery_configuration.enabled
    optional    boolean    body    是否启用日志上报。
  --protocol_configuration.mcp.search_configuration.score_threshold
    optional    string    body    语义检索相似得分阈值。
  --protocol_configuration.mcp.search_configuration.search_type
    optional    string    body    搜索类型。
  --protocol_configuration.mcp.search_configuration.top_n
    optional    integer    body    语义检索返回的工具数量。
  --protocol_configuration.mcp.session_configuration.enabled
    optional    boolean    body    会话管理开关。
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

1. 执行 `hcloud AgentArts UpdateCoreGateway --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts UpdateCoreGateway --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "description": "value",
    "log_delivery_configuration": {
      "enabled": true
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
        }
      }
    },
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "gateway_id": "value"
  }
}
```

```bash
hcloud AgentArts UpdateCoreGateway --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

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

### 成功响应示例（HTTP 200）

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
### 错误响应示例（HTTP 404）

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
