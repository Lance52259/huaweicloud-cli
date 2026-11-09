# RunDataAuthorizationAction

该API用于将数据库或数据表的数据权限赋给指定的其他用户。
说明：
被赋权用户所在用户组的所属区域需具有Tenant Guest权限。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/user-authorization`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --action
    required    string    body    指定赋权或回收。值为：grant，revoke或update。
    说明：
    当用户同时拥有grant和revoke权限的时候才有权限使用update操作。
  --privileges.[N].object
    required    string    body    被赋权的数据对象，命名方式为：
    “databases.数据库名”，则数据库下面的所有数据都将被共享。
    “databases.数据库名.tables.表名”, 指定的表的数据将被共享。
    “databases.数据库名.tables.表名.columns.列名”，指定的列将被共享。
    "jobs.flink.flink作业ID"，指定的作业将被共享。
    "groups.程序包组名"，指定的程序包组将被共享。
    "resources.程序包名"，指定程序包将被共享。
  --privileges.[N].privileges.[N]
    required    array<string>    body    待赋权、回收或更新的权限列表。
    说明：
    若“action”为“update”，更新列表为空，则表示回收用户在该数据库或表的所有权限
  --user_name
    required    string    body    被赋权的用户名称，该用户将有权访问指定的数据库或数据表，被收回或者更新访问权限。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DLI RunDataAuthorizationAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RunDataAuthorizationAction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "action": "grant",
    "privileges": [
      {
        "object": "databases.db1.tables.tb2.columns.column1",
        "privileges": [
          {}
        ]
      }
    ],
    "user_name": "user2"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud DLI RunDataAuthorizationAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  is_success
    boolean    执行请求是否成功。“true”表示请求执行成功。
  message
    string    系统提示信息，执行成功时，信息可能为空。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "is_success": true,
  "message": "string"
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
