# PatchGroup

修改现有用户组的部分属性，和管理用户组中的用户。
约束条件
IAM身份中心对此API操作具有以下约束。
- 请求中只允许使用displayName、 members和externalId属性
- 单个请求中最多允许100个成员更改

- 云服务：IdentityCenterSCIM（IdentityCenterSCIM）
- 接口版本：v1
- 请求方式：`PATCH /{{tenant_id}}/scim/v2/Groups/{{group_id}}`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --group_id
    required    string    path    用户组的全局唯一标识符（ID）
  --tenant_id
    required    string    path    租户的全局唯一标识符（ID）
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

1. **获取操作参数JSON骨架**

执行 `hcloud IdentityCenterSCIM PatchGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterSCIM PatchGroup --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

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
    "group_id": "value",
    "tenant_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud IdentityCenterSCIM PatchGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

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
