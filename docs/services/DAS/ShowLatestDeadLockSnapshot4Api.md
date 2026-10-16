# ShowLatestDeadLockSnapshot4Api

查询最新死锁快照

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-latest-dead-lock-snapshot`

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
    optional    integer    query    死锁id
```

## 请求示例

```bash
hcloud DAS ShowLatestDeadLockSnapshot4Api --cli-profile=profileName --project_id=value --connection_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  find_lock
    boolean    是否找到有锁
  happen_time
    integer    发生时间（ms）
  mysql_dead_lock.raw
    string    原始死锁内容
  mysql_dead_lock.happen_time
    integer    发生时间（ms）
  mysql_dead_lock.time
    string    死锁时间
  mysql_dead_lock.rollback_trx_id
    string    回滚事务ID
  mysql_dead_lock.mysql_transactions.[N].session_id
    string    会话ID
  mysql_dead_lock.mysql_transactions.[N].thread_id
    string    线程ID
  mysql_dead_lock.mysql_transactions.[N].request_type
    string    请求类型
  mysql_dead_lock.mysql_transactions.[N].transaction_id
    string    事务ID
  mysql_dead_lock.mysql_transactions.[N].table
    string    涉及表
  mysql_dead_lock.mysql_transactions.[N].waiting_lock
    string    等待锁
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_index
    string    等待锁索引名
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_type
    string    等待锁索引类型
  mysql_dead_lock.mysql_transactions.[N].holding_lock
    string    持有锁
  mysql_dead_lock.mysql_transactions.[N].holding_lock_index
    string    持有锁索引
  mysql_dead_lock.mysql_transactions.[N].holding_lock_type
    string    持有锁索引类型
  mysql_dead_lock.mysql_transactions.[N].sql
    string    SQL语句
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
