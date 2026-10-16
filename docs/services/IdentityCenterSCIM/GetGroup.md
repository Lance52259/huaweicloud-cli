# GetGroup

查询现有用户组的详情信息。
暂不支持
IAM身份中心暂不支持此API操作的以下方面。
- 查询用户组详情接口和列出用户组接口返回空成员列表

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`GET /{{tenant_id}}/scim/v2/Groups/{{group_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --group_id
    required    string    path    用户组的全局唯一标识符（ID）
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
```

## 请求示例

```bash
hcloud IdentityCenterSCIM GetGroup --cli-profile=profileName --group_id=value --tenant_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "displayName": "SCIM用户组名g1",
  "id": "0efaa0db-6aa4-7aaa-6aa5-c222aaaaf31a",
  "members": [
    {
      "$ref": "../Users/ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9",
      "type": "User",
      "value": "ac6aa714-daa7-1aaa-aaa2-6715aaaa4dd9"
    }
  ],
  "meta": {
    "created": "2023-04-08T14:53:43Z",
    "lastModified": "2023-04-08T14:53:43Z",
    "resourceType": "Group"
  },
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:Group"
  ]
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
