# ListCoreGatewaySupportedFeatures

查询网关支持特性列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/gateway-supported-features`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_id
    optional    string    query    **参数解释：**
    网关的唯一标识符。
    网关ID获取方式：
    1. 进入AgentArts平台，在左侧导航栏选择“托管与运行 > 网关”，进入网关界面。
    2. 在网关列表中“网关名称/ID”处复制网关ID即可。
    **约束限制：**
    不涉及。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
    **默认取值：**
    不涉及。
  --limit
    optional    integer    query    **参数解释：**
    返回的最大结果数。
    **约束限制：**
    不涉及。
    **取值范围：**
    int32，取值范围为1-100条。
    **默认取值：**
    50
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    int32，取值范围为0-100000条。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud AgentArts ListCoreGatewaySupportedFeatures --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  supported_features.[N]
    array<string>    **参数解释：**
    网关支持的特性名称。
    - 'inference_target': 支持创建推理目标
    - 'session_management': 支持会话管理
    - 'mcp_protocol_versions': 支持选择MCP协议版本
    - 'targets_status_management': 支持目标状态管理
    - 'semantic_search': 支持语义检索
    - 'debug': 支持调测能力
    **取值范围：**
    长度为1-36个字符。
  size
    integer    **参数解释：**
    当前页返回的特性数量。
    **取值范围：**
    取值为 0-100个。
  total
    integer    **参数解释：**
    特性总数。
    **取值范围：**
    取值为 0-1000000个。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 1,
  "supported_features": [
    "inference_target"
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.02000300",
  "error_msg": "认证信息无法识别",
  "error_reason": "认证信息无法识别",
  "error_suggestion": "使用正确的认证信息访问"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.02000400",
  "error_msg": "请求过于频繁，请稍后重试",
  "error_reason": "请求过于频繁，请稍后重试",
  "error_suggestion": "稍后重试"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "服务连接超时",
  "error_reason": "服务连接超时",
  "error_suggestion": "请稍后重试"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
