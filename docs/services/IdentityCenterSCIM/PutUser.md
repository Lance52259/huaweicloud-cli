# PutUser

更新现有用户。
暂不支持
IAM身份中心暂不支持此API操作的以下方面。
- ims、photos、x509Certificates、entitlements和password属性
- manager的displayName子属性
- emails、addresses和phoneNumbers的display子属性

约束条件
IAM身份中心对此API操作具有以下约束。
- 必须填写userName、displayName、schemas属性，name属性中的familyName、givenName子属性，emails属性中的value、primary、type子属性
- addresses可以包含字母、重音字符、符号、数字、标点符号、空格（正常和不换行）
- 我们不支持多值属性中的多个值（例如emails,addresses,phoneNumbers）
- emails属性值必须标记为primary
- 不能指定groups属性
- userName字段可以包含字母、数字和部分符号_+=,.@-

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`PUT /{{tenant_id}}/scim/v2/Users/{{user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
  --user_id
    required    string    path    用户的全局唯一标识符（ID）
  --displayName
    required    string    body    包含用户显示名称的字符串
  --emails.[N].primary
    required    boolean    body    一个布尔值，表示这是否是用户的主电子邮箱
  --emails.[N].type
    required    string    body    表示电子邮箱类型的字符串
  --emails.[N].value
    required    string    body    包含电子邮箱地址的字符串
  --name.familyName
    required    string    body    用户的姓氏
  --name.givenName
    required    string    body    用户的名字
  --schemas.[N]
    required    array<string>    body    概要
  --userName
    required    string    body    用户名，用于标识用户的唯一字符串
  --active
    optional    boolean    body    表示用户是否启用
  --addresses.[N].country
    optional    string    body    国家或地区
  --addresses.[N].formatted
    optional    string    body    包含要显示的地址的格式化版本的字符串
  --addresses.[N].locality
    optional    string    body    地址位置
  --addresses.[N].postalCode
    optional    string    body    邮政编码
  --addresses.[N].primary
    optional    boolean    body    一个布尔值，表示这是否是用户的主地址
  --addresses.[N].region
    optional    string    body    区域
  --addresses.[N].streetAddress
    optional    string    body    街道
  --addresses.[N].type
    optional    string    body    表示地址类型的字符串
  --externalId
    optional    string    body    外部标识符
  --id
    optional    string    body    用户的全局唯一标识符（ID）
  --locale
    optional    string    body    包含用户地理区域或位置的字符串
  --name.formatted
    optional    string    body    包含要显示的名称的格式化版本的字符串
  --name.honorificPrefix
    optional    string    body    用户的尊称前缀
  --name.honorificSuffix
    optional    string    body    用户的尊称后缀
  --name.middleName
    optional    string    body    用户的中间名
  --nickName
    optional    string    body    包含用户昵称的字符串
  --phoneNumbers.[N].primary
    optional    boolean    body    一个布尔值，表示这是否是用户的主电话号码
  --phoneNumbers.[N].type
    optional    string    body    表示电话号码类型的字符串
  --phoneNumbers.[N].value
    optional    string    body    包含电话号码的字符串
  --preferredLanguage
    optional    string    body    包含用户首选语言的字符串
  --profileUrl
    optional    string    body    包含可能与用户关联的URL的字符串
  --timezone
    optional    string    body    包含用户时区的字符串
  --title
    optional    string    body    包含用户头衔的字符串
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.costCenter
    optional    string    body    成本中心
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.department
    optional    string    body    部门
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.division
    optional    string    body    分部
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.employeeNumber
    optional    string    body    员工编号
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.manager.value
    optional    string    body    经理
  --urn:ietf:params:scim:schemas:extension:enterprise:2.0:User.organization
    optional    string    body    组织
  --userType
    optional    string    body    指示用户类型的字符串
```

## 请求示例

1. 执行 `hcloud IdentityCenterSCIM PutUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterSCIM PutUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "active": true,
    "addresses": [
      {
        "country": "value",
        "formatted": "value",
        "locality": "value",
        "postalCode": "value",
        "primary": true,
        "region": "value",
        "streetAddress": "value",
        "type": "value"
      }
    ],
    "displayName": "value",
    "emails": [
      {
        "primary": true,
        "type": "value",
        "value": "value"
      }
    ],
    "externalId": "value",
    "id": "value",
    "locale": "value",
    "name": {
      "familyName": "value",
      "formatted": "value",
      "givenName": "value",
      "honorificPrefix": "value",
      "honorificSuffix": "value",
      "middleName": "value"
    },
    "nickName": "value",
    "phoneNumbers": [
      {
        "primary": true,
        "type": "value",
        "value": "value"
      }
    ],
    "preferredLanguage": "value",
    "profileUrl": "value",
    "schemas": [
      {}
    ],
    "timezone": "value",
    "title": "value",
    "urn:ietf:params:scim:schemas:extension:enterprise:2": {
      "0:User": {
        "costCenter": "value",
        "department": "value",
        "division": "value",
        "employeeNumber": "value",
        "manager": {
          "value": "value"
        },
        "organization": "value"
      }
    },
    "userName": "value",
    "userType": "value"
  },
  "path": {
    "tenant_id": "value",
    "user_id": "value"
  }
}
```

```bash
hcloud IdentityCenterSCIM PutUser --cli-profile=profileName --cli-jsonInput=request.json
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
