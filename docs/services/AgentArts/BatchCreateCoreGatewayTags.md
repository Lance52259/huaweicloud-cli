# BatchCreateCoreGatewayTags

批量添加网关标签。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`POST /v1/gateways/{{gateway_id}}/tags/create`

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

```bash
hcloud AgentArts BatchCreateCoreGatewayTags --cli-profile=profileName --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "invalid parameters"
}
```
### 错误响应示例（HTTP 401）

```json
{
  "error_code": "AgentArts.02000002",
  "error_msg": "Authentication failed: invalid token"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "IAM.0082",
      "error_msg": "Authentication information is incorrect or you have no permissions"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000003",
  "error_msg": "Authentication failed: you have no permission of IAM"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error_code": "AgentArts.02000004",
  "error_msg": "Resource not found"
}
```
### 错误响应示例（HTTP 429）

```json
{
  "error_code": "AgentArts.02000005",
  "error_msg": "Too many requests: please retry later"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "AgentArts.02000006",
  "error_msg": "System error. Please retry."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
