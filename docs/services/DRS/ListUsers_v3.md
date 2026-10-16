# ListUsers

数据库的迁移过程中，迁移用户需要进行单独处理，该接口可以查询源库的用户信息。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/jobs/{{job_id}}/get-src-user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --job_id
    required    string    path    任务ID
```

## 请求示例

```bash
hcloud DRS ListUsers/v3 --cli-profile=profileName --project_id=value --job_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  job_id
    string    任务id
  is_global_password
    string    是否使用全局密码
  message
    string    错误码
  user_list.[N].id
    string    用户账户id。
  user_list.[N].account
    string    账户。
  user_list.[N].comment
    string    说明。
  user_list.[N].is_transfer
    boolean    是否支持迁移
  user_list.[N].privileges
    string    权限
  user_list.[N].password
    string    密码。
  user_list.[N].roles.[N]
    array<string>    账号拥有的角色
  user_list.[N].selected
    boolean    是否选择。
  user_list.[N].no_privileges
    string    无法同步的用户权限
  user_list.[N].parent_account
    string    父用户
  user_list.[N].no_parent_account
    string    无法同步父子关系的父用户
  roles_list.[N].role
    string    角色。
  roles_list.[N].comment
    string    说明。
  roles_list.[N].is_transfer
    boolean    是否支持迁移。
  roles_list.[N].privileges
    string    角色权限。
  roles_list.[N].inherits_roles.[N]
    array<string>    继承的角色。
  roles_list.[N].selected
    boolean    是否选择。
  is_success
    boolean    是否成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "message": "SUCCESS",
  "roles_list": [
    {
      "comment": "",
      "inherits_roles": [
        "admin.roletest1",
        "admin.roletest3",
        "fastunit.roletest1"
      ],
      "is_transfer": true,
      "privileges": "GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, PROCESS, REFERENCES, INDEX, ALTER, SHOW DATABASES, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER ON *.* GRANT XA_RECOVER_ADMIN ON *.*",
      "role": "admin.roletest4",
      "selected": null
    }
  ],
  "user_list": [
    {
      "account": "admin.testuser2",
      "comment": "",
      "id": "admin.testuser2",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "admin.clusterAdmin"
      ],
      "selected": null
    },
    {
      "account": "admin.test_inc_admin_mgo",
      "comment": "",
      "id": "admin.test_inc_admin_mgo",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "mgo.read",
        "admin.readAnyDatabase",
        "local.read"
      ],
      "selected": null
    },
    {
      "account": "fastunit.test_full_fastunit_noread",
      "comment": "",
      "id": "fastunit.test_full_fastunit_noread",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "admin.readAnyDatabase"
      ],
      "selected": null
    },
    {
      "account": "admin.test_full",
      "comment": "",
      "id": "admin.test_full",
      "is_transfer": true,
      "password": null,
      "privileges": null,
      "roles": [
        "fastunit.read",
        "admin.readAnyDatabase"
      ],
      "selected": null
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
