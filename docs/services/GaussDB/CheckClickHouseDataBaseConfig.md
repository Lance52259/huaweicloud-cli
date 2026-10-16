# CheckClickHouseDataBaseConfig

数据同步库配置校验。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/database-check`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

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
  --db_configs.[N].param_name
    required    string    body    库同步配置参数名。可通过“查询ClickHouse数据同步的库参数配置”接口查询。
  --db_configs.[N].value
    required    string    body    库同步配置参数值。
  --source_database_name
    required    string    body    源数据库名。
  --source_instance_id
    required    string    body    源实例ID，严格匹配UUID规则。
  --table_repl_config.repl_type
    required    string    body    表同步类型。
    取值范围：
    - white_list：白名单，此时表范围不能为空。
    - black_list：黑名单，此时表范围为空则选择所有表。
  --table_repl_config.tables.[N]
    required    array<string>    body    白名单或黑名单的表范围。
  --source_node_id
    optional    string    body    源节点ID。TaurusDB只读节点ID。如为空，则取TaurusDB主节点ID。
```

## 请求示例

1. 执行 `hcloud GaussDB CheckClickHouseDataBaseConfig --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB CheckClickHouseDataBaseConfig --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "db_configs": [
      {
        "param_name": "value",
        "value": "value"
      }
    ],
    "source_database_name": "value",
    "source_instance_id": "value",
    "source_node_id": "value",
    "table_repl_config": {
      "repl_type": "value",
      "tables": [
        {}
      ]
    }
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud GaussDB CheckClickHouseDataBaseConfig --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  database_name
    string    源数据库名称。
  db_config_check_results.[N].param_name
    string    库同步配置参数名。
  db_config_check_results.[N].value
    string    库同步配置参数值。
  db_config_check_results.[N].check_result
    string    校验结果。
    取值范围：
    - success：成功
    - fail：失败
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "database_name": "blackwhite_0017_22525694",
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
