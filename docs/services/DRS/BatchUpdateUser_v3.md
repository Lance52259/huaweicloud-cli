# BatchUpdateUser

数据库的迁移过程中，迁移用户需要进行单独处理，该接口可以批量设置需要迁移的用户和角色。

- 云服务：DRS（DRS）
- 接口版本：v3
- 请求方式：`PUT /v3/{{project_id}}/jobs/batch-update-user`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型
  --jobs.[N].is_migrate_user
    required    boolean    body    是否迁移用户
  --jobs.[N].is_set_password
    required    boolean    body    是否设置密码
  --jobs.[N].job_id
    required    string    body    任务ID
  --jobs.[N].is_sync_object_privilege
    optional    boolean    body    是否同步权限，不填默认为false，PG同步使用。
  --jobs.[N].list.[N].account
    optional    string    body    用户
  --jobs.[N].list.[N].comment
    optional    string    body    说明
  --jobs.[N].list.[N].id
    optional    string    body    用户账户ID。
  --jobs.[N].list.[N].is_set_password
    optional    boolean    body    是否重置密码。
  --jobs.[N].list.[N].is_transfer
    optional    boolean    body    是否支持迁移
  --jobs.[N].list.[N].password
    optional    string    body    密码
  --jobs.[N].list.[N].privileges.[N]
    optional    array<string>    body    权限列表
  --jobs.[N].list.[N].roles.[N]
    optional    array<string>    body    角色
  --jobs.[N].list.[N].selected
    optional    boolean    body    是否选择。
  --jobs.[N].password
    optional    string    body    全局密码。
  --jobs.[N].user_roles.[N].comment
    optional    string    body    说明
  --jobs.[N].user_roles.[N].inherits_roles.[N]
    optional    array<string>    body    继承角色列表
  --jobs.[N].user_roles.[N].is_transfer
    optional    boolean    body    是否支持迁移。
  --jobs.[N].user_roles.[N].privileges
    optional    string    body    权限
  --jobs.[N].user_roles.[N].role
    optional    string    body    角色
  --jobs.[N].user_roles.[N].selected
    optional    boolean    body    是否选择。
```

## 请求示例

1. 执行 `hcloud DRS BatchUpdateUser/v3 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS BatchUpdateUser/v3 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "jobs": [
      {
        "is_migrate_user": true,
        "is_set_password": true,
        "is_sync_object_privilege": true,
        "job_id": "value",
        "list": [
          {
            "account": "value",
            "comment": "value",
            "id": "value",
            "is_set_password": true,
            "is_transfer": true,
            "password": "value",
            "privileges": [
              {}
            ],
            "roles": [
              {}
            ],
            "selected": true
          }
        ],
        "password": "value",
        "user_roles": [
          {
            "comment": "value",
            "inherits_roles": [
              {}
            ],
            "is_transfer": true,
            "privileges": "value",
            "role": "value",
            "selected": true
          }
        ]
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DRS BatchUpdateUser/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  all_counts
    integer    总数
  results.[N].job_id
    string    任务id
  results.[N].is_global_password
    string    是否使用全局密码
  results.[N].message
    string    错误码
  results.[N].user_list.[N].id
    string    用户账户id。
  results.[N].user_list.[N].account
    string    账户。
  results.[N].user_list.[N].comment
    string    说明。
  results.[N].user_list.[N].is_transfer
    boolean    是否支持迁移
  results.[N].user_list.[N].privileges
    string    权限
  results.[N].user_list.[N].password
    string    密码。
  results.[N].user_list.[N].roles.[N]
    array<string>    账号拥有的角色
  results.[N].user_list.[N].selected
    boolean    是否选择。
  results.[N].user_list.[N].no_privileges
    string    无法同步的用户权限
  results.[N].user_list.[N].parent_account
    string    父用户
  results.[N].user_list.[N].no_parent_account
    string    无法同步父子关系的父用户
  results.[N].roles_list.[N].role
    string    角色。
  results.[N].roles_list.[N].comment
    string    说明。
  results.[N].roles_list.[N].is_transfer
    boolean    是否支持迁移。
  results.[N].roles_list.[N].privileges
    string    角色权限。
  results.[N].roles_list.[N].inherits_roles.[N]
    array<string>    继承的角色。
  results.[N].roles_list.[N].selected
    boolean    是否选择。
  results.[N].is_success
    boolean    是否成功
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "all_counts": 1,
  "results": [
    {
      "is_success": true,
      "job_id": "71604be1-f441-42f1-a09f-c5a52f0djb15"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
