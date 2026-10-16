# ListInnodbLocks

查询InnoDB锁等待列表。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/innodb-locks`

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
    required    string    path    实例ID
  --db_user_id
    required    string    query    数据库用户ID。用户使用数据库账号与数据库建立的连接ID（数据库用户ID由注册数据库用户接口创建）。
```

## 请求示例

```bash
hcloud DAS ListInnodbLocks --cli-profile=profileName --project_id=value --instance_id=value --db_user_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  innodb_trx.[N].trx_id
    string    事务ID
  innodb_trx.[N].trx_state
    string    事务状态
  innodb_trx.[N].trx_started
    string    事务开始时间
  innodb_trx.[N].trx_wait_started
    string    事务等待开始时间
  innodb_trx.[N].trx_mysql_thread_id
    string    会话ID，同ListProcesses接口返回的id。
  innodb_trx.[N].trx_query
    string    事务运行的SQL语句
  innodb_trx.[N].trx_tables_locked
    string    加行锁的表数量
  innodb_trx.[N].trx_rows_locked
    string    锁定的行数量（近似值）
  innodb_trx.[N].trx_rows_modified
    string    事务插入或者修改的行数
  innodb_trx.[N].trx_isolation_level
    string    隔离级别
  innodb_trx.[N].innodb_wait_locks.[N].lock_id
    string    锁ID
  innodb_trx.[N].innodb_wait_locks.[N].lock_trx_id
    string    事务ID
  innodb_trx.[N].innodb_wait_locks.[N].lock_mode
    string    锁模式，取值为S[,GAP], X[,GAP], IS[,GAP], IX[,GAP], AUTO_INC, and UNKNOWN。
  innodb_trx.[N].innodb_wait_locks.[N].lock_type
    string    锁类型，取值为RECORD或TABLE。RECORD为行锁, TABLE为表锁
  innodb_trx.[N].innodb_wait_locks.[N].lock_table
    string    加锁的表
  innodb_trx.[N].innodb_wait_locks.[N].lock_index
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的索引，如果是表锁为null
  innodb_trx.[N].innodb_wait_locks.[N].lock_space
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的索引，如果是表锁为null
  innodb_trx.[N].innodb_wait_locks.[N].lock_page
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的页号，如果是表锁为null
  innodb_trx.[N].innodb_wait_locks.[N].lock_rec
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的堆号，如果是表锁为null
  innodb_trx.[N].innodb_wait_locks.[N].lock_data
    string    事务锁住的主键值，若是表锁，则该值为null
  innodb_trx.[N].innodb_hold_locks.[N].lock_id
    string    锁ID
  innodb_trx.[N].innodb_hold_locks.[N].lock_trx_id
    string    事务ID
  innodb_trx.[N].innodb_hold_locks.[N].lock_mode
    string    锁模式，取值为S[,GAP], X[,GAP], IS[,GAP], IX[,GAP], AUTO_INC, and UNKNOWN。
  innodb_trx.[N].innodb_hold_locks.[N].lock_type
    string    锁类型，取值为RECORD或TABLE。RECORD为行锁, TABLE为表锁
  innodb_trx.[N].innodb_hold_locks.[N].lock_table
    string    加锁的表
  innodb_trx.[N].innodb_hold_locks.[N].lock_index
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的索引，如果是表锁为null
  innodb_trx.[N].innodb_hold_locks.[N].lock_space
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的索引，如果是表锁为null
  innodb_trx.[N].innodb_hold_locks.[N].lock_page
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的页号，如果是表锁为null
  innodb_trx.[N].innodb_hold_locks.[N].lock_rec
    string    如果是lock_type='RECORD' 行级锁 ,为锁住的堆号，如果是表锁为null
  innodb_trx.[N].innodb_hold_locks.[N].lock_data
    string    事务锁住的主键值，若是表锁，则该值为null
  innodb_lock_waits.[N].requesting_trx_id
    string    申请锁资源的事务ID
  innodb_lock_waits.[N].requested_lock_id
    string    申请的锁的ID
  innodb_lock_waits.[N].blocking_trx_id
    string    阻塞的事务ID
  innodb_lock_waits.[N].blocking_lock_id
    string    阻塞的锁的ID
  count
    integer    当前持有或等待锁的事务数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 2,
  "innodb_lock_waits": [
    {
      "blocking_lock_id": "1080882971:27750:3:2",
      "blocking_trx_id": "1080882971",
      "requested_lock_id": "1080883393:27750:3:2",
      "requesting_trx_id": "1080883393"
    }
  ],
  "innodb_trx": [
    {
      "innodb_hold_locks": [],
      "innodb_wait_locks": [
        {
          "lock_data": "0x0000005528EC",
          "lock_id": "1080883393:27750:3:2",
          "lock_index": "GEN_CLUST_INDEX",
          "lock_mode": "X",
          "lock_page": "3",
          "lock_rec": "2",
          "lock_space": "27750",
          "lock_table": "`abc`.`adfasdf`",
          "lock_trx_id": "1080883393",
          "lock_type": "RECORD"
        }
      ],
      "trx_id": "1080883393",
      "trx_isolation_level": "REPEATABLE READ",
      "trx_mysql_thread_id": "115602",
      "trx_query": "DELETE FROM adfasdf WHERE  id =1",
      "trx_rows_locked": "1",
      "trx_rows_modified": "0",
      "trx_started": "2021-01-14 18:49:26",
      "trx_state": "LOCK WAIT",
      "trx_tables_locked": "1",
      "trx_wait_started": "2021-01-14 18:49:26"
    },
    {
      "innodb_hold_locks": [
        {
          "lock_data": "0x0000005528EC",
          "lock_id": "1080882971:27750:3:2",
          "lock_index": "GEN_CLUST_INDEX",
          "lock_mode": "X",
          "lock_page": "3",
          "lock_rec": "2",
          "lock_space": "27750",
          "lock_table": "`abc`.`adfasdf`",
          "lock_trx_id": "1080882971",
          "lock_type": "RECORD"
        }
      ],
      "innodb_wait_locks": [],
      "trx_id": "1080882971",
      "trx_isolation_level": "REPEATABLE READ",
      "trx_mysql_thread_id": "115598",
      "trx_query": "DELETE FROM adfasdf WHERE  id =1",
      "trx_rows_locked": "1",
      "trx_rows_modified": "0",
      "trx_started": "2021-01-14 18:49:25",
      "trx_state": "LOCK WAIT",
      "trx_tables_locked": "1",
      "trx_wait_started": "2021-01-14 18:49:25"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
