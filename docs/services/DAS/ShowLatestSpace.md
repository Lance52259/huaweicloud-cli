# ShowLatestSpace

获取最新空间

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/space/get-latest-space`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --engine_type
    required    string    query    数据库引擎类型
  --node_id
    optional    string    query    节点ID
```

## 请求示例

```bash
hcloud DAS ShowLatestSpace --cli-profile=profileName --project_id=value --instance_id=value --engine_type=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  update_time
    integer    更新时间
  buy_storage_bytes
    integer    MySQL购买空间
  used_storage_bytes
    integer    MySQL已使用空间
  last_storage_bytes
    integer    MySQL剩余空间
  buy_storage_percent
    number    MySQL使用空间占比
  data_usage_bytes
    integer    数据空间
  data_usage_percent
    number    数据空间占比
  binlog_usage_bytes
    integer    binlog空间
  binlog_usage_percent
    number    binlog空间占比
  relay_log_usage_bytes
    integer    relayLog空间
  relay_log_usage_percent
    number    relayLog空间占比
  audit_log_usage_bytes
    integer    auditLog空间
  audit_log_usage_percent
    number    auditLog空间占比
  slow_log_usage_bytes
    integer    slowLog空间
  slow_log_usage_percent
    number    slowLog空间占比
  temp_usage_bytes
    integer    临时空间
  temp_usage_percent
    number    临时空间占比
  undo_log_usage_bytes
    integer    undoLog空间
  undo_log_usage_percent
    number    undoLog空间占比
  other_usage_bytes
    integer    其他空间
  other_usage_percent
    number    其他空间占比
  too_many_files
    boolean    是否文件过多
  page_usage_bytes
    number    TaurusDB数据空间
  total_space
    integer    SQLServer总空间
  total_usage
    integer    SQLServer已使用空间
  avail_size
    integer    SQLServer可用空间
  data
    number    SQLServer数据空间
  log
    number    SQLServer log空间
  runtime
    number    SQLServer runtime
  slow_log
    number    SQLServer slow_log空间
  audit_log
    number    SQLServer audit_log空间
  tempdb
    number    SQLServer tempdb空间
  msdb
    number    SQLServer msdb空间
  used_size_bytes
    integer    DDS磁盘使用量
  total_size_bytes
    integer    DDS磁盘总量
  avg_daily_growth_bytes
    number    DDS近一周日均增长
  estimated_available_days
    integer    DDS预计可用天数
  data_size_bytes
    integer    DDS数据空间
  oplog_size_bytes
    integer    DDS oplog空间
  other_size_bytes
    integer    DDS其他空间
  wal_size
    number    PostgreSQL wallog空间
  data_size
    number    PostgreSQL数据空间
  pgaudit_log_size
    number    PostgreSQL auditlog空间
  pgsql_tmp_size
    number    PostgreSQL临时空间
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
