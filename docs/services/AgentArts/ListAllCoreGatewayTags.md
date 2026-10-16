# ListAllCoreGatewayTags

查询账号下所有网关标签列表。

- 云服务：AgentArts（AgentArts）
- 接口版本：v1
- 请求方式：`GET /v1/gateways/tags`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --limit
    optional    integer    query    **参数解释：**
    查询记录数。
    **约束限制：**
    必须为正整数。
    **取值范围：**
    1-100。
    **默认取值：**
    100。
  --offset
    optional    integer    query    **参数解释：**
    返回结果偏移量。
    **约束限制：**
    必须为非负整数。
    **取值范围：**
    0-100000。
    **默认取值：**
    0。
```

## 请求示例

```bash
hcloud AgentArts ListAllCoreGatewayTags --cli-profile=profileName
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    **参数解释：**
    总记录数。
    **取值范围：**
    非负整数。
  tags.[N].key
    string    **参数解释：**
    标签键。
    **取值范围：**
    最大长度128个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
  tags.[N].values.[N]
    array<string>    **参数解释：**
    标签值。
    **取值范围：**
    最大长度255个unicode字符，可用 UTF-8 格式表示的字母、数字和空格，以及以下字符：_ . : / = + - @。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "tags": [
    {
      "key": "key1",
      "values": [
        "value1"
      ]
    }
  ],
  "total_count": 1
}
```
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
