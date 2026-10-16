# ListCoreGatewayTargets

列出指定网关的所有目标服务，支持分页功能。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/core/gateways/{{gateway_id}}/targets`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --gateway_id
    required    string    path    **参数解释：**
    网关的唯一标识符。
    网关ID获取方式：
    1. 进入AgentArts平台，在左侧导航栏选择“开发中心 > 组件库 ”，选择“网关”页签。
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
    整数类型，取值为1-100。
    **默认取值：**
    50
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    不涉及。
    **取值范围：**
    整数类型，取值为1-100000。
    **默认取值：**
    0
```

## 请求示例

```bash
hcloud AgentArts ListCoreGatewayTargets --cli-profile=profileName --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  targets.[N].target_id
    string    **参数解释：**
    目标服务的唯一标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  targets.[N].gateway_id
    string    **参数解释：**
    所属网关的标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
  targets.[N].name
    string    **参数解释：**
    目标服务名称。
    **取值范围：**
    长度为 1-50 个字符，匹配以字母数字开头和结尾、中间可含0到48个字母数字或短横线的字符串，符合正则条件^[a-zA-Z0-9]\([a-zA-Z0-9-]{0,48}[a-zA-Z0-9])?$。
  targets.[N].status
    string    **参数解释：**
    目标服务状态。
    **取值范围：**
    - `creating`: 创建中
    - `updating`: 更新中
    - `ready`: 就绪可用
    - `failed`: 失败
    - `deleting`: 删除中
    - `synchronize_pending`: 等待同步中
    - `synchronizing`: 同步中
    - `active`: 在线
    - `inactive`: 离线
  targets.[N].inactive_reason
    string    **参数解释：**
    目标服务离线状态原因。
    **取值范围：**
    长度为 1-100 个字符。
  targets.[N].target_type
    string    **参数解释：**
    目标服务类型。
    **取值范围：**
    - `mcp_server`: MCP 服务器
    - `openapi`: 基于 OpenAPI 规范的 REST API
  targets.[N].created_at
    string    **参数解释：**
    创建时间。
    **取值范围：**
    不涉及。
  targets.[N].updated_at
    string    **参数解释：**
    更新时间。
    **取值范围：**
    不涉及。
  size
    integer    **参数解释：**
    当前页返回的目标服务数量。
    **取值范围：**
    取值为 0-100。
  total
    integer    **参数解释：**
    目标服务总数。
    **取值范围：**
    取值为 0-1000000。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "size": 1,
  "targets": [
    {
      "created_at": "2024-01-15T10:30:00Z",
      "gateway_id": "b2fc0463-8b28-46c5-87ba-6267295ffc57",
      "name": "my-target",
      "status": "ready",
      "target_id": "25497155-11d8-44ca-be20-8ab1904a4107",
      "target_type": "mcp_server",
      "updated_at": "2024-01-15T10:30:00Z"
    }
  ],
  "total": 1
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000002",
  "error_msg": "请求参数不正确"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000102",
  "error_msg": "网关未找到"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000500",
  "error_msg": "内部服务器错误"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
