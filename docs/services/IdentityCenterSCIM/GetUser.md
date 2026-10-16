# GetUser

查询现有用户的详情信息。

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`GET /{{tenant_id}}/scim/v2/Users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
  --user_id
    required    string    path    用户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterSCIM GetUser --cli-profile=profileName --tenant_id=value --user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active": true,
  "displayName": "xxx",
  "emails": [
    {
      "primary": true,
      "type": "work",
      "value": "xxx"
    }
  ],
  "externalId": "123456",
  "id": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
  "meta": {
    "created": "2023-04-08T14:53:43Z",
    "lastModified": "2023-04-08T14:53:43Z",
    "resourceType": "User"
  },
  "name": {
    "familyName": "xxx",
    "formatted": "xxx",
    "givenName": "xxx",
    "honorificPrefix": "xxx",
    "honorificSuffix": "xxx",
    "middleName": "xxx"
  },
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User"
  ],
  "userName": "xxx",
  "userType": "xxx"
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
