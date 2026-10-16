# ListClickHouseDataBaseParameter

查询数据同步的库参数配置。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/replication/database-parameter`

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
```

## 请求示例

```bash
hcloud GaussDB ListClickHouseDataBaseParameter --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  db_parameters.[N].param_name
    string    参数名称。
  db_parameters.[N].data_type
    string    参数类型。
  db_parameters.[N].default_value
    string    参数默认值。
  db_parameters.[N].value_range
    string    参数取值范围。
  db_parameters.[N].description
    string    参数描述。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "db_parameters": [
    {
      "data_type": "String",
      "default_value": "QUERY_SNAPSHOT",
      "description": "默认隔离级别，仅对MaterializeMySQL 引擎有效,可以是“read_uncommitted”，这意味着没有 MVCC 支持，“read_committed”，它保留查询（包括子查询）中的事务完整性，或“query_snapshot”，它保留事务完整性并以牺牲数据新鲜度为代价删除重复和删除的行。",
      "param_name": "default_isolation_level",
      "value_range": "READ_COMMITTED|READ_UNCOMMITTED|QUERY_RAW|QUERY_SNAPSHOT"
    },
    {
      "data_type": "String",
      "default_value": "true",
      "description": "创建快照以支持mvcc_isolation_level='query_snapshot'",
      "param_name": "enable_snapshots",
      "value_range": "true|false"
    },
    {
      "data_type": "String",
      "default_value": "true",
      "description": "支持chunk级别的并行复制，复制会更快",
      "param_name": "enable_chunk_level",
      "value_range": "true|false"
    },
    {
      "data_type": "Integer",
      "default_value": "1",
      "description": "全量复制最大线程数",
      "param_name": "max_sync_threads",
      "value_range": "1-2"
    },
    {
      "data_type": "String",
      "default_value": "false",
      "description": "允许在全量同步期间块级任务生成中将数字字符串视为整数",
      "param_name": "treat_numeric_string_as_integer",
      "value_range": "true|false"
    },
    {
      "data_type": "Integer",
      "default_value": "86400",
      "description": "允许binlog保存的最小时长，如果binlog保存的时间小于该阈值，同步会报失败。0表示不做限制。",
      "param_name": "min_binlog_expire_logs_seconds",
      "value_range": "0-2592000"
    },
    {
      "data_type": "Integer",
      "default_value": "2000000",
      "description": "内存中允许缓存数据的最大行数（对于单表和无法查询的缓存数据而言）。当行数超过时，数据将被物化",
      "param_name": "max_rows_in_buffer",
      "value_range": "1-10000000"
    },
    {
      "data_type": "Integer",
      "default_value": "6000000",
      "description": "内存中允许缓存的最大行数（用于数据库和无法查询的缓存数据而言）。当行数超过时，数据将被物化",
      "param_name": "max_rows_in_buffers",
      "value_range": "1-10000000"
    },
    {
      "data_type": "Integer",
      "default_value": "200000000",
      "description": "数据在内存中允许缓存的最大字节数（对于单表和无法查询的缓存数据）。当字节数超过时，数据将被物化",
      "param_name": "max_bytes_in_buffer",
      "value_range": "1-1000000000"
    },
    {
      "data_type": "Integer",
      "default_value": "600000000",
      "description": "数据在内存中允许缓存的最大字节数（对于数据库和无法查询的缓存数据）。当字节数超过时，数据将被物化",
      "param_name": "max_bytes_in_buffers",
      "value_range": "1-1000000000"
    },
    {
      "data_type": "Integer",
      "default_value": "5000",
      "description": "允许数据缓存在内存中的最大时长(毫秒)",
      "param_name": "max_flush_data_time",
      "value_range": "1-10000"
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
