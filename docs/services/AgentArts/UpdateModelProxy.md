# UpdateModelProxy

修改模型代理。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`PUT /v1/core/model-proxy/{{gateway_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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
hcloud AgentArts UpdateModelProxy --cli-profile=profileName --gateway_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  gateway_id
    string    **参数解释：**
    网关的唯一标识符。
    **取值范围：**
    匹配标准的UUID格式（8-4-4-4-12的十六进制数字串，由连字符分隔），符合正则条件^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$。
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
    string    **参数解释：**
    模型代理创建时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
  updated_at
    string    **参数解释：**
    模型代理最后更新时间戳。
    **取值范围：**
    遵循ISO 8601标准格式，例如：2022-11-09 16:37:24。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "created_at": "2022-11-09 16:37:24",
  "gateway_id": "aaac0463-8b28-46c5-87ba-6267295ffc57",
  "updated_at": "2022-11-09 16:37:24"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "AgentArts.02000001",
  "error_msg": "请求参数错误",
  "error_reason": "请求参数错误",
  "error_suggestion": "根据接口返回的具体原因修改请求参数"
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
### 错误响应示例（HTTP 403）

```json
{
  "details": [
    {
      "error_code": "IAM.0082",
      "error_msg": "权限不足，拒绝访问"
    }
  ],
  "encoded_authorization_message": "eyJlcnJvciI6ICJVbmF1dGhvcml6ZWQifQ==",
  "error_code": "AgentArts.02000200",
  "error_msg": "没有权限执行该操作",
  "error_reason": "没有权限执行该操作",
  "error_suggestion": "请检查权限是否配置正确"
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
