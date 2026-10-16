# ServiceProviderConfig

查询IAM身份中心的SCIM相关配置信息。

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`GET /{{tenant_id}}/scim/v2/ServiceProviderConfig`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterSCIM ServiceProviderConfig --cli-profile=profileName --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "authenticationSchemes": [
    {
      "description": "Authentication scheme using the AAA Authentication Standard",
      "documentationUri": null,
      "name": "Authentication Name",
      "primary": true,
      "specUri": "http://www.example.org/doc/auth1234",
      "type": "authenticationtype"
    }
  ],
  "bulk": {
    "maxOperations": null,
    "maxPayloadSize": null,
    "supported": false
  },
  "changePassword": {
    "supported": false
  },
  "documentationUri": null,
  "etag": {
    "supported": false
  },
  "filter": {
    "maxResults": null,
    "supported": false
  },
  "patch": {
    "supported": false
  },
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:ServiceProviderConfig"
  ],
  "sort": {
    "supported": false
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### 错误响应示例（HTTP 403）

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### 错误响应示例（HTTP 404）

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### 错误响应示例（HTTP 409）

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "detail": "string",
  "schema": "string",
  "schemas": [
    "string"
  ],
  "status": 0,
  "timeStamp": "string"
}
```

## 常见错误码

该云服务暂无内置错误码数据。
