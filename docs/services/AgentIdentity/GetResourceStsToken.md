# GetResourceStsToken

Retrieves temporary STS credentials from a specified STS credential provider

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`POST /v1/sts/token`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --agency_session_name
    required    string    body    An identifier for the assumed agency session
  --resource_credential_provider_name
    required    string    body    Name of the STS credential provider to retrieve STS credentials from
  --duration_seconds
    optional    integer    body    The duration, in seconds, of the agency session
  --policy
    optional    string    body    An IAM policy in JSON format that you want to use as an inline session policy
  --source_identity
    optional    string    body    The source identity specified by the principal that is calling the operation
  --tags.[N].key
    optional    string    body    The key identifier, or name, of the tag
  --tags.[N].value
    optional    string    body    The string value that's associated with the key of the tag
  --transitive_tag_keys.[N]
    optional    array<string>    body    A list of keys for session tags that you want to set as transitive
  --workload_access_token
    optional    string    body    Identity token of the workload requesting the STS token
```

## 请求示例

1. 执行 `hcloud AgentIdentity GetResourceStsToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity GetResourceStsToken --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "agency_session_name": "value",
    "duration_seconds": 1,
    "policy": "value",
    "resource_credential_provider_name": "value",
    "source_identity": "value",
    "tags": [
      {
        "key": "value",
        "value": "value"
      }
    ],
    "transitive_tag_keys": [
      {}
    ],
    "workload_access_token": "value"
  }
}
```

```bash
hcloud AgentIdentity GetResourceStsToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  assumed_agency
    object    Contains information about the assumed agency
  assumed_agency.id
    string    A unique identifier that contains the agency ID and the agency session name
  assumed_agency.urn
    string    The URN of the assumed agency
  credentials
    object    Credentials for API authentication
  credentials.access_key_id
    string    The access key ID that identifies the temporary security credentials
  credentials.expiration
    string    The date and time on which the current credentials expire
  credentials.secret_access_key
    string    The secret access key that can be used to sign requests
  credentials.security_token
    string    The token that users must pass to the service API to use the temporary credentials
  source_identity
    string    The source identity specified by the principal that is calling the operation
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "assumed_agency": {
    "id": "string",
    "urn": "string"
  },
  "credentials": {
    "access_key_id": "string",
    "expiration": "string",
    "secret_access_key": "string",
    "security_token": "string"
  },
  "source_identity": "string"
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
### 错误响应示例（HTTP 401）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 403）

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
### 错误响应示例（HTTP 429）

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### 错误响应示例（HTTP 500）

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
