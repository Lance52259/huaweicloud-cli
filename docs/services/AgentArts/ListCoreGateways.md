# ListCoreGateways

检索所有网关的列表，支持可选的过滤和分页功能。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/gateways`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_id
    optional    string    query    按网关ID过滤，支持多个ID（最多支持20个ID）。
  --limit
    optional    integer    query    返回的最大结果数。
  --name
    optional    string    query    按名称过滤网关，支持模糊匹配。
  --offset
    optional    integer    query    返回结果偏移量。
  --status
    optional    string    query    按状态过滤网关。
```

## 请求示例

1. 执行 `hcloud AgentArts ListCoreGateways --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentArts ListCoreGateways --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "query": {
    "gateway_id": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "status": "value"
  }
}
```

```bash
hcloud AgentArts ListCoreGateways --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gateways.[N].gateway_id
    string    网关的唯一标识符。
  gateways.[N].name
    string    网关名称。
  gateways.[N].status
    string    网关的当前状态。
  gateways.[N].protocol_type
    string    网关协议类型。
  gateways.[N].authorizer_type
    string    授权器类型。
  gateways.[N].agency_name
    string    委托名称。
  gateways.[N].tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  gateways.[N].tags.[N].value
    string    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  gateways.[N].created_at
    string    网关创建时间戳。
  gateways.[N].updated_at
    string    网关最后更新时间戳。
  size
    integer    当前页返回的网关数量。
  total
    integer    网关总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "gateways": [
    {
      "agency_name": "string",
      "authorizer_type": "custom_jwt",
      "created_at": "string",
      "gateway_id": "string",
      "name": "string",
      "protocol_type": "mcp",
      "status": "active",
      "tags": [
        {
          "key": "Environment",
          "value": "production"
        }
      ],
      "updated_at": "string"
    }
  ],
  "size": 0,
  "total": 0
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
