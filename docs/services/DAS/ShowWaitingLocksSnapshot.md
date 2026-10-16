# ShowWaitingLocksSnapshot

查询InnoDB锁等待快照

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-waiting-locks-snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    连接ID
  --id
    required    integer    query    InnoDB锁等待快照ID
```

## 请求示例

```bash
hcloud DAS ShowWaitingLocksSnapshot --cli-profile=profileName --project_id=value --connection_id=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  trx.[N].trx_id
    string    事务ID
  trx.[N].trx_state
    string    事务状态
  trx.[N].trx_started
    string    事务开始时间
  trx.[N].trx_started_timestamp
    integer    事务开始时间戳
  trx.[N].trx_requested_lock_id
    string    事务当前正在等待锁的Id
  trx.[N].trx_wait_started
    string    事务开始等待时间
  trx.[N].trx_wait_started_timestamp
    integer    事务开始等待时间戳
  trx.[N].trx_weight
    string    事务权重
  trx.[N].trx_mysql_thread_id
    string    会话ID
  trx.[N].trx_query
    string    事务正在执行的SQL语句
  trx.[N].trx_operation_state
    string    事务当前操作状态
  trx.[N].trx_tables_in_use
    string    当前事务执行的SQL中使用的表个数
  trx.[N].trx_tables_locked
    string    当前执行SQL的行锁数量
  trx.[N].trx_lock_structs
    string    事务保留的锁数量
  trx.[N].trx_lock_memory_bytes
    string    事务锁住的内存大小
  trx.[N].trx_rows_locked
    string    事务锁住的行记录数
  trx.[N].trx_rows_modified
    string    事务更改的行数
  trx.[N].trx_concurrency_tickets
    string    事务并发票数
  trx.[N].trx_isolation_level
    string    事务隔离级别
  lock_waits_infos.[N]
    array<object>    InnoDB锁等待信息
  wait_lock_count
    integer    等待锁的会话的数量
  hold_lock_count
    integer    持有锁的会话的数量
  time_greater_than_count
    integer    等锁时间大于阈值的会话的数量
  lock_wait_threshold_second
    integer    InnoDB锁等待时间阈值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
