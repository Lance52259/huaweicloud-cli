# DeleteCoreGateway

永久删除指定 ID 的网关。此操作无法撤销。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`DELETE /v1/core/gateways/{{gateway_id}}`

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
```

## 请求示例

```bash
hcloud AgentArts DeleteCoreGateway --cli-profile=profileName --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000000",
  "error_msg": "string",
  "error_reason": "string",
  "error_suggestion": "string"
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
