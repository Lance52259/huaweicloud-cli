# ListClickHouseDataBaseReplicationConfig

查看数据同步配置。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/config`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
  --database_name
    required    string    query    数据库名。
```

## 请求示例

```bash
hcloud GaussDB ListClickHouseDataBaseReplicationConfig --cli-profile=profileName --project_id=value --instance_id=value --database_name=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构


## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_info": {
    "database_name": "blackwhite_0018_61474479",
    "db_config_check_results": [
      {
        "check_result": "success",
        "param_name": "default_isolation_level",
        "value": "QUERY_SNAPSHOT"
      },
      {
        "check_result": "success",
        "param_name": "enable_snapshots",
        "value": "true"
      },
      {
        "check_result": "success",
        "param_name": "enable_chunk_level",
        "value": "true"
      },
      {
        "check_result": "success",
        "param_name": "max_sync_threads",
        "value": "1"
      },
      {
        "check_result": "success",
        "param_name": "treat_numeric_string_as_integer",
        "value": "false"
      },
      {
        "check_result": "success",
        "param_name": "min_binlog_expire_logs_seconds",
        "value": "86400"
      },
      {
        "check_result": "success",
        "param_name": "max_rows_in_buffer",
        "value": "2000000"
      },
      {
        "check_result": "success",
        "param_name": "max_rows_in_buffers",
        "value": "6000000"
      },
      {
        "check_result": "success",
        "param_name": "max_bytes_in_buffer",
        "value": "200000000"
      },
      {
        "check_result": "success",
        "param_name": "max_bytes_in_buffers",
        "value": "600000000"
      },
      {
        "check_result": "success",
        "param_name": "max_flush_data_time",
        "value": "5000"
      }
    ]
  },
  "is_tables_change": false,
  "last_error_of_alter_table": null,
  "new_table_repl_config": {
    "repl_type": null,
    "tables": null
  },
  "source_instance_id": "77aa4096cb824a61b93dab5ca00ecc8fin07",
  "source_node_id": "57bfeacf6e8d4eb685ea907372374b35no07",
  "table_infos": [],
  "table_repl_config": {
    "repl_type": "black_list",
    "tables": []
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
