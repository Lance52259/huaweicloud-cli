# RunDataAuthorizationAction

该API用于将数据库或数据表的数据权限赋给指定的其他用户。
说明：
被赋权用户所在用户组的所属区域需具有Tenant Guest权限。

- 云服务：DLI（DLI）
- 接口版本：v1
- 请求方式：`PUT /v1.0/{{project_id}}/user-authorization`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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

1. 执行 `hcloud DLI RunDataAuthorizationAction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DLI RunDataAuthorizationAction --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "action": "value",
    "privileges": [
      {
        "object": "value",
        "privileges": [
          {}
        ]
      }
    ],
    "user_name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI RunDataAuthorizationAction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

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
