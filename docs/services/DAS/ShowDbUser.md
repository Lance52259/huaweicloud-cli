# ShowDbUser

查询注册在DAS里的数据库用户信息。此接口不能查询数据库实例上的数据库用户对象。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/db-users/{{db_user_id}}`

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
```

## 请求示例

```bash
hcloud DAS ShowDbUser --cli-profile=profileName --project_id=value --db_user_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  db_user.db_user_id
    string    数据库用户ID
  db_user.db_username
    string    数据库用户名称
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_user": {
    "db_user_id": "2e407f6b-8c09-494a-a62f-31b01439596f",
    "db_username": "root"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
