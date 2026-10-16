# Oauth2Authorize

Core OAuth2 authorization endpoint following RFC 9126 PAR spec, only accepts authorization request via request_uri parameter to trigger user authorization flow

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`GET /v1/oauth2/authorize`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --request_uri
    required    string    query    OAuth 2.0 PAR standard request URI, references authorization parameters for the OAuth2 flow
```

## 请求示例

```bash
hcloud AgentIdentity Oauth2Authorize --cli-profile=profileName --request_uri=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 错误响应示例（HTTP 400）

```json
{
  "error": "string",
  "error_description": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "error": "string",
  "error_description": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error": "string",
  "error_description": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
