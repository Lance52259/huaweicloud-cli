# RegisterDbUser

此接口是将数据库用户和密码注册进DAS系统，同时会返回一个数据库用户ID ，后续调用其他接口时（如查询实例会话列表接口）需要用到此数据库用户ID。密码为加密存储，且仅用于DAS API相关功能。此接口不会在数据库实例上创建数据库用户对象。请确保输入的用户名和密码是已经存在并且是正确的。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/db-users`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID
  --datastore_type
    required    string    body    数据库类型，取值为MySQL
  --db_user_password
    required    string    body    数据库用户密码
  --db_username
    required    string    body    数据库用户名称
```

## 请求示例

1. 执行 `hcloud DAS RegisterDbUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS RegisterDbUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "datastore_type": "value",
    "db_user_password": "value",
    "db_username": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS RegisterDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  db_user_id
    string    数据库用户ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_user_id": "2e407f6b-8c09-494a-a62f-31b01439596f"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
