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

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud IdentityCenterSCIM PatchGroup --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud IdentityCenterSCIM PatchGroup --skeleton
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
    "group_id": "value",
    "tenant_id": "value"
  }
}
```

```bash
hcloud IdentityCenterSCIM PatchGroup --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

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
