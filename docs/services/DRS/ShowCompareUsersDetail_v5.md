# ShowCompareUsersDetail

查询用户对比详情

- 云服务：DRS（DRS）
- 接口版本：v5
- 请求方式：`GET /v5/{{project_id}}/jobs/{{job_id}}/compare/users/{{compare_job_id}}`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。
  --compare_job_id
    required    string    path    对比任务的ID。
  --job_id
    required    string    path    任务ID。
  --limit
    optional    string    query    查询返回记录的数量限制，默认为10。
  --offset
    optional    string    query    偏移量，表示查询该偏移量后面的记录，默认为0。
```

## 请求示例

1. 执行 `hcloud DRS ShowCompareUsersDetail/v5 --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DRS ShowCompareUsersDetail/v5 --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "compare_job_id": "value",
    "job_id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": "value",
    "offset": "value"
  }
}
```

```bash
hcloud DRS ShowCompareUsersDetail/v5 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    用户对比信息的总数
  user_compare_info.[N].id
    string    id
  user_compare_info.[N].src_user_name
    string    源数据库账号名称
  user_compare_info.[N].tar_user_name
    string    目标数据库账号名称
  user_compare_info.[N].src_privileges
    string    源数据库账号权限
  user_compare_info.[N].tar_privileges
    string    目标数据库账号权限
  user_compare_info.[N].is_target_existed
    boolean    目标端是否存在，取值：
    - false：不存在
    - true：存在
  user_compare_info.[N].compare_result
    integer    对比结果，取值：
    - INCONSISTENT：不一致
    - UNABLE_TO_COMPARE：无法比对
    - CONSISTENT：一致
    - TARGET_SCHEMA_NOT_EXIST：目标库不存在
    - COMPARE_FAILED：比对失败
    - COMPARING：比对中
    - WAITING_COMPARE：等待比对
    - UNKNOWN：未知错误
  user_compare_info.[N].created_at
    string    创建时间
  user_compare_info.[N].updated_at
    string    更新时间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "total_count": 3,
  "user_compare_info": [
    {
      "compare_result": 2,
      "created_at": "2025-12-01T10:30:45Z",
      "dst_privileges": "GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, PROCESS, REFERENCES, INDEX, ALTER, SHOW DATABASES, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE ROLE, DROP ROLE ON *.* TO `root`@`%` WITH GRANT OPTION;GRANT XA_RECOVER_ADMIN ON *.* TO `root`@`%` WITH GRANT OPTION",
      "id": "acc-1001",
      "is_target_existed": true,
      "src_privileges": "GRANT SELECT, INSERT, UPDATE, DELETE, CREATE, DROP, RELOAD, PROCESS, REFERENCES, INDEX, ALTER, SHOW DATABASES, CREATE TEMPORARY TABLES, LOCK TABLES, EXECUTE, REPLICATION SLAVE, REPLICATION CLIENT, CREATE VIEW, SHOW VIEW, CREATE ROUTINE, ALTER ROUTINE, CREATE USER, EVENT, TRIGGER, CREATE ROLE, DROP ROLE ON *.* TO `root`@`%` WITH GRANT OPTION;GRANT XA_RECOVER_ADMIN ON *.* TO `root`@`%` WITH GRANT OPTION",
      "src_user_name": "job-20251201-001",
      "tar_user_name": "db_user_001",
      "updated_at": "2025-12-01T14:22:10Z"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DRS.M00202",
  "error_msg": "The value of limit is invalid."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
