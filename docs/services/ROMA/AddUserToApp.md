# AddUserToApp

- 设置应用的用户成员，为空数组时会清空已有应用成员列表
- 设置动作为全量更新非增量更新，应用的成员列表都会替换为当次请求的应用成员列表


- 云服务：ROMA（ROMA）
- 接口版本：v2
- 请求方式：`PUT /v2/{{project_id}}/instances/{{instance_id}}/apps/{{app_id}}/users`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --app_id
    required    string    path    应用ID
  --instance_id
    required    string    path    实例ID
  --users.[N].id
    optional    string    body    用户ID
  --users.[N].roles.[N]
    optional    array<string>    body    应用权限角色
    - read：应用下资源只读权限，至少要存在此权限，包括API调试
    - access：应用下资源的访问管理权限
    - delete：应用下资源的删除权限
    - modify：应用下资源的修改权限，包括API发布、下线
    - admin：应用和应用下资源的权限
    - 仅提供admin时，会自动应用其它所有权限
    - 未提供read时会自动应用read权限
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud ROMA AddUserToApp --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud ROMA AddUserToApp --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "users": [
      {
        "id": "string",
        "roles": [
          {}
        ]
      }
    ]
  },
  "path": {
    "app_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud ROMA AddUserToApp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    应用的总成员数量
  id
    string    应用ID
  users.[N].id
    string    用户ID
  users.[N].name
    string    用户名称
  users.[N].roles.[N]
    array<string>    应用权限角色
    - read：应用下资源只读权限，至少要存在此权限，包括API调试
    - access：应用下资源的访问管理权限
    - delete：应用下资源的删除权限
    - modify：应用下资源的修改权限，包括API发布、下线
    - admin：应用和应用下资源的权限
    - 仅提供admin时，会自动应用其它所有权限
    - 未提供read时会自动应用read权限
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "id": "b2e6b145-4f3f-4a80-aa45-f4b8029f95a3",
  "total": 1,
  "users": [
    {
      "id": "string",
      "name": "string",
      "roles": [
        "read, access, delete, modify, admin"
      ]
    }
  ]
}
```
### 错误响应示例（HTTP 403）

```json
{
  "error_code": "ROMA.00000101",
  "error_details": "some error details here",
  "error_msg": "error summary",
  "request_id": "13760c1fe8655e61209b75665e9bef43"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
