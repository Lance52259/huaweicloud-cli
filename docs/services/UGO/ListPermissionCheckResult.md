# ListPermissionCheckResult

查询权限检查结果。permission_check_status 为 "SUCCESS" 或者 "FAILED" 时，才能调用该接口。

- 云服务：UGO（UGO）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/migration-projects/{{migration_project_id}}/permission-result`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --migration_project_id
    required    string    path    迁移项目ID。
  --limit
    optional    integer    query    每页显示的条目数量。
  --offset
    optional    integer    query    分页查询的偏移量。
```

## 请求示例

```bash
hcloud UGO ListPermissionCheckResult --cli-profile=profileName --project_id=value --migration_project_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    权限检查的总条目个数。
  passed_permission_items.[N].permission_type
    string    权限类型。
  passed_permission_items.[N].schema_name
    string    schema名称。
  passed_permission_items.[N].description
    string    权限描述。
  passed_permission_items.[N].status
    string    是否通过。
  passed_permission_items.[N].failed_reason
    string    失败原因。
  passed_permission_items.[N].failed_detail
    string    失败详情。
  passed_permission_items.[N].suggest_solution.[N]
    array<string>    解决建议。
  alarm_permission_items.[N].permission_type
    string    权限类型。
  alarm_permission_items.[N].schema_name
    string    schema名称。
  alarm_permission_items.[N].description
    string    权限描述。
  alarm_permission_items.[N].status
    string    是否通过。
  alarm_permission_items.[N].failed_reason
    string    失败原因。
  alarm_permission_items.[N].failed_detail
    string    失败详情。
  alarm_permission_items.[N].suggest_solution.[N]
    array<string>    解决建议。
  failed_permission_items.[N].permission_type
    string    权限类型。
  failed_permission_items.[N].schema_name
    string    schema名称。
  failed_permission_items.[N].description
    string    权限描述。
  failed_permission_items.[N].status
    string    是否通过。
  failed_permission_items.[N].failed_reason
    string    失败原因。
  failed_permission_items.[N].failed_detail
    string    失败详情。
  failed_permission_items.[N].suggest_solution.[N]
    array<string>    解决建议。
  passed_count
    integer    权限检查的通过条目个数。
  alarm_count
    integer    权限检查的告警条目个数。
  failed_count
    integer    权限检查的失败条目个数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_count": 3,
  "alarm_permission_items": [
    {
      "description": "Permission to Create/Drop MATERIALIZED_VIEW",
      "failed_detail": "User does not have the permission to Create/Drop/Alter TABLE",
      "failed_reason": "Permission not found.",
      "permission_type": "MATERIALIZED_VIEW Create Permission",
      "schema_name": "SYNTAX_MIG_SCHEMA",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Create/Drop/Alter Privilege, for example:- GRANT CREATE, DROP, ALTER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    },
    {
      "description": "Check whether user has the super user privilege",
      "failed_detail": "User does not have Super User privilege",
      "failed_reason": "Permission not found.",
      "permission_type": "SUPERUSER Privilege",
      "schema_name": "",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Super User Privilege, for example:- GRANT SUPER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    }
  ],
  "passed_count": 116,
  "passed_permission_items": [
    {
      "description": "Permission to Create/Drop MATERIALIZED_VIEW",
      "failed_detail": "User does not have the permission to Create/Drop/Alter TABLE",
      "failed_reason": "Permission not found.",
      "permission_type": "MATERIALIZED_VIEW Create Permission",
      "schema_name": "SYNTAX_MIG_SCHEMA",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Create/Drop/Alter Privilege, for example:- GRANT CREATE, DROP, ALTER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    },
    {
      "description": "Check whether user has the super user privilege",
      "failed_detail": "User does not have Super User privilege",
      "failed_reason": "Permission not found.",
      "permission_type": "SUPERUSER Privilege",
      "schema_name": "",
      "status": "alarm",
      "suggest_solution": [
        "Provide user with Super User Privilege, for example:- GRANT SUPER ON *.* TO \"{user}\"@\"{host}\";"
      ]
    }
  ],
  "total_count": 119
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
