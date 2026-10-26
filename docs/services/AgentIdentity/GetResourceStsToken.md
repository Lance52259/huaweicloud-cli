# GetResourceStsToken

Retrieves temporary STS credentials from a specified STS credential provider

- 云服务：AgentIdentity（AgentIdentity）
- 接口版本：v1
- 请求方式：`POST /v1/sts/token`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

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

1. **获取操作参数JSON骨架**

执行 `hcloud AgentIdentity GetResourceStsToken --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud AgentIdentity GetResourceStsToken --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud AgentIdentity GetResourceStsToken --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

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
