# UpdateApiKeyCredentialProvider

Updates the API key of an existing API key credential provider.

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`PUT /v1/api-key-credential-providers/{{credential_provider_name}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --credential_provider_name
    required    string    path    The name of the credential provider.
  --api_key
    optional    string    body    The updated API key for the credential provider.
  --tags.[N].key
    optional    string    body    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  --tags.[N].value
    optional    string    body    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
```

## 请求示例

1. 执行 `hcloud AgentIdentity UpdateApiKeyCredentialProvider --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity UpdateApiKeyCredentialProvider --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "api_key": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "credential_provider_name": "value"
  }
}
```

```bash
hcloud AgentIdentity UpdateApiKeyCredentialProvider --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  credential_provider
    string    -
  credential_provider.api_key_secret
    string    -
  credential_provider.api_key_secret.secret_id
    string    The secret identifier.
  credential_provider.api_key_secret.secret_name
    string    The secret name.
  credential_provider.created_at
    string    -
  credential_provider.name
    string    -
  credential_provider.tags
    array    自定义标签列表。
  credential_provider.tags.key
    string    标签键，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"="、"+"、"-"、"@"符号的任意组合，但是首尾不能包含空格以及不能使用"\_sys\_"为开头，长度范围[1,128]。
  credential_provider.tags.value
    string    标签值，可以包含任意语种字母、数字、空格以及"_"、"."、":"、"/"、"="、"+"、"-"、"@"符号的任意组合，可以是空字符串，长度范围[0,255]。
  credential_provider.updated_at
    string    -
  credential_provider.urn
    string    The Uniform Resource Name (URN) of the credential provider.
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "credential_provider": {
    "api_key_secret": {
      "secret_id": "string",
      "secret_name": "string"
    },
    "created_at": "2025-01-01T00:00:00Z",
    "name": "string",
    "tags": [
      {
        "key": "string",
        "value": "string"
      }
    ],
    "updated_at": "2025-01-01T00:00:00Z",
    "urn": "string"
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
