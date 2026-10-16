# ShowPrecheckResult

获取mysql5.7升级mysql8.0预检查结果

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/upgrade-version/precheck-result`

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
    required    string    path    实例id
```

## 请求示例

```bash
hcloud RDS ShowPrecheckResult --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_upgrade_precheck": {
    "checks_performed": [
      {
        "description": "Warning: The following objects use the utf8mb3 character set. It is recommended to convert them to use utf8mb4 instead, for improved Unicode support.",
        "detected_problems": [
          {
            "db_object": "mysql",
            "description": "schema's default character set: utf8",
            "level": "Warning"
          }
        ],
        "documentation_link": "https://dev.mysql.com/doc/refman/8.0/en/charset-unicode-utf8mb3.html",
        "id": "utf8mb3Check",
        "status": "OK",
        "title": "Usage of utf8mb3 charset"
      },
      {
        "description": "Warning: Following system variables that were detected as being used will be removed. Please update your system to not rely on them before the upgrade.",
        "detected_problems": [
          {
            "db_object": "innodb_file_format_max",
            "description": "is set and will be removed",
            "level": "Warning"
          },
          {
            "db_object": "query_cache_size",
            "description": "is set and will be removed",
            "level": "Warning"
          }
        ],
        "documentation_link": "https://dev.mysql.com/doc/refman/8.0/en/added-deprecated-removed.html#optvars-removed",
        "id": "removedSysVars",
        "status": "OK",
        "title": "Removed system variables"
      },
      {
        "description": "Warning: Following system variables that are not defined in your configuration file will have new default values. Please review if you rely on their current values and if so define them before performing upgrade.",
        "detected_problems": [
          {
            "db_object": "collation_server",
            "description": "default value will change from latin1_swedish_ci to utf8mb4_0900_ai_ci",
            "level": "Warning"
          },
          {
            "db_object": "event_scheduler",
            "description": "default value will change from OFF to ON",
            "level": "Warning"
          },
          {
            "db_object": "innodb_max_dirty_pages_pct",
            "description": "default value will change from 75 (%)  90 (%)",
            "level": "Warning"
          },
          {
            "db_object": "innodb_max_dirty_pages_pct_lwm",
            "description": "default value will change from_0 (%) to 10 (%)",
            "level": "Warning"
          },
          {
            "db_object": "innodb_undo_tablespaces",
            "description": "default value will change from 0 to 2",
            "level": "Warning"
          },
          {
            "db_object": "log_error_verbosity",
            "description": "default value will change from 3 (Notes) to 2 (Warning)",
            "level": "Warning"
          },
          {
            "db_object": "max_error_count",
            "description": "default value will change from 64 to 1024",
            "level": "Warning"
          },
          {
            "db_object": "optimizer_trace_max_mem_size",
            "description": "default value will change from 16KB to 1MB",
            "level": "Warning"
          },
          {
            "db_object": "performance_schema_consumer_events_transactions_current",
            "description": "default value will change from OFF to ON",
            "level": "Warning"
          },
          {
            "db_object": "performance_schema_consumer_events_transactions_history",
            "description": "default value will change from OFF to ON",
            "level": "Warning"
          },
          {
            "db_object": "slave_rows_search_algorithms",
            "description": "default value will change from 'INDEX_SCAN, TABLE_SCAN' to 'INDEX_SCAN, HASH_SCAN'",
            "level": "Warning"
          },
          {
            "db_object": "table_open_cache",
            "description": "default value will change from 2000 to 4000",
            "level": "Warning"
          }
        ],
        "documentation_link": "https://mysqlserverteam.com/new-defaults-in-mysql-8-0/",
        "id": "sysVarsNewDefaults",
        "status": "OK",
        "title": "System variables with new default values"
      },
      {
        "description": "Warning: By default zero date/datetime/timestamp values are no longer allowed in MySQL, as of 5.7.8 NO_ZERO_IN_DATE and NO_ZERO_DATE are included in SQL_MODE by default. These modes should be used with strict mode as they will be merged with strict mode in a future release. If you do not include these modes in your SQL_MODE setting, you are able to insert date/datetime/timestamp values that contain zeros. It is strongly advised to replace zero values with valid ones, as they may not work correctly in the future.",
        "detected_problems": [
          {
            "db_object": "global.sql_mode",
            "description": "does not contain either NO_ZERO_DATE or NO_ZERO_IN_DATE which allows insertion of zero dates",
            "level": "Warning"
          }
        ],
        "documentation_link": "https://lefred.be/content/mysql-8-0-and-wrong-dates/",
        "id": "zeroDatesCheck",
        "status": "OK",
        "title": "Zero Date, Datetime, and Timestamp values"
      }
    ],
    "result": 0
  },
  "display": true,
  "download_link": "https://dbsbucket-xxxxxxx/xxxxxxxxxxxxxxxxx",
  "instance_status_check_list": [
    "readOnly_exists_sql_limit",
    "related_to_ddm"
  ],
  "result_code": 1,
  "status": "finished",
  "updated_at": 1744186721503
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
