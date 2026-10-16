# PatchUser

修改现有用户的部分属性。
暂不支持
IAM身份中心暂不支持此API操作的以下方面。
- 对userName或active属性执行多个PATCH操作
- ims、photos、x509Certificates、entitlements和password属性
- manager的displayName子属性
- emails、addresses和phoneNumbers的display子属性

约束条件
IAM身份中心对此API操作具有以下约束。
- 支持的操作是add、replace和remove
- 必须指定操作
- remove操作需要指定属性路径
- add和replace操作需要指定属性的值
- 仅允许修改userName、active、externalId、displayName、nickName、profileUrl、title、userType、preferredLanguage、locale、timezone、name、enterprise、emails、addresses和phoneNumbers属性
- 过滤器中仅支持eq运算符
- userName或active属性不支持remove操作
- 我们不支持多值属性中的多个值（例如emails,addresses,phoneNumbers）。这些属性中的每一个都只允许有一个值

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`PATCH /{{tenant_id}}/scim/v2/Users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
  --user_id
    required    string    path    用户的全局唯一标识符（ID）
  --Operations.[N].op
    required    string    body    要执行的修改操作类型。
    add：添加属性，replace：替换属性，remove：删除属性
  --schemas.[N]
    required    array<string>    body    概要
  --Operations.[N].path
    optional    string    body    要修改的属性路径
  --Operations.[N].value
    optional    object    body    要修改的属性值。执行删除操作时不填写
```

## 请求示例

1. 执行 `hcloud IdentityCenterSCIM PatchUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterSCIM PatchUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "Operations": [
      {
        "op": "value",
        "path": "value",
        "value": "value"
      }
    ],
    "schemas": [
      {}
    ]
  },
  "path": {
    "tenant_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IdentityCenterSCIM PatchUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "active": false,
  "addresses": [
    {
      "country": "xxx",
      "formatted": "xxx",
      "locality": "xxx",
      "postalCode": "123456",
      "primary": true,
      "region": "xxx",
      "streetAddress": "xxx",
      "type": "work"
    }
  ],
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
  "locale": "zh-CN",
  "meta": {
    "created": "2023-04-08T14:53:43Z",
    "lastModified": "2023-04-16T21:32:55Z",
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
  "nickName": "xxx",
  "phoneNumbers": [
    {
      "primary": true,
      "type": "work",
      "value": "xxx"
    }
  ],
  "preferredLanguage": "zh-CN",
  "schemas": [
    "urn:ietf:params:scim:schemas:core:2.0:User"
  ],
  "timezone": "xxx",
  "title": "xxx",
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
