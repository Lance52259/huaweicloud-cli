# UpdateDbUser

修改注册在DAS里的数据库用户名和密码。此接口不会修改数据库实例上的数据库用户对象的用户名和密码。请确保输入的用户名和密码是已经存在并且是正确的。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/db-users/{{db_user_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --db_user_id
    required    string    path    数据库用户ID。用户使用数据库账号与数据库建立的连接ID（数据库用户ID由注册数据库用户接口创建）。
  --instance_id
    required    string    path    实例ID
  --db_user_password
    required    string    body    数据库用户密码
  --db_username
    required    string    body    数据库用户名称
```

## 请求示例

1. 执行 `hcloud DAS UpdateDbUser --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS UpdateDbUser --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_user_password": "value",
    "db_username": "value"
  },
  "path": {
    "db_user_id": "value",
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DAS UpdateDbUser --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  result
    string    修改结果，修改成功返回OK
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "result": "OK"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
