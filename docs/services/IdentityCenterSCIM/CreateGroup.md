# CreateGroup

使用SCIM协议，同步用户组到IAM身份中心。
约束条件
IAM身份中心对此API操作具有以下约束。
- displayName、schemas为必填项
- 在单个请求中最多可以添加100个成员

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`POST /{{tenant_id}}/scim/v2/Groups`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
  --displayName
    required    string    body    包含用户组显示名称的字符串
  --schemas.[N]
    required    array<string>    body    概要
  --externalId
    optional    string    body    外部标识符
  --members.[N].$ref
    optional    string    body    成员的引用信息
  --members.[N].type
    optional    string    body    成员类型
    User：用户
  --members.[N].value
    optional    string    body    成员的全局唯一标识符（ID）
```

## 请求示例

1. 执行 `hcloud IdentityCenterSCIM CreateGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterSCIM CreateGroup --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "displayName": "value",
    "externalId": "value",
    "members": [
      {
        "$ref": "value",
        "type": "value",
        "value": "value"
      }
    ],
    "schemas": [
      {}
    ]
  },
  "path": {
    "tenant_id": "value"
  }
}
```

```bash
hcloud IdentityCenterSCIM CreateGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 201）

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
