# ShowLatestDeadLockSnapshot

获取死锁的快照信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/show-latestdeadlock-snapshot`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --connection_id
    required    string    path    连接id
  --id
    required    integer    query    死锁id
```

## 请求示例

```bash
hcloud DAS ShowLatestDeadLockSnapshot --cli-profile=profileName --project_id=value --connection_id=value --id=1
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  mysql_dead_lock.raw
    string    原始的、未经解析的 MySQL 死锁日志文本
  mysql_dead_lock.time
    string    死锁事件发生的日期和时间
  mysql_dead_lock.happen_time
    integer    死锁事件发生的 Unix 时间戳（毫秒级）
  mysql_dead_lock.rollback_trx_id
    string    MySQL 在检测到死锁后，会自动选择一个事务进行回滚（通常是代价较小的那个）
  mysql_dead_lock.mysql_transactions.[N].table
    string    事务操作的具体表
  mysql_dead_lock.mysql_transactions.[N].sql
    string    前正在执行或最近执行的 SQL 语句
  mysql_dead_lock.mysql_transactions.[N].session_id
    string    会话的 ID
  mysql_dead_lock.mysql_transactions.[N].thread_id
    string    线程id
  mysql_dead_lock.mysql_transactions.[N].request_type
    string    请求类型
  mysql_dead_lock.mysql_transactions.[N].transaction_id
    string    内部的事务 ID
  mysql_dead_lock.mysql_transactions.[N].waiting_lock
    string    事务正在等待的锁的详细描述
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_index
    string    正在等待的锁是针对表的索引
  mysql_dead_lock.mysql_transactions.[N].waiting_lock_type
    string    正在等待的锁的具体类型
  mysql_dead_lock.mysql_transactions.[N].holding_lock
    string    该事务当前持有的锁的详细描述
  mysql_dead_lock.mysql_transactions.[N].holding_lock_index
    string    持有的锁的针对表的索引
  mysql_dead_lock.mysql_transactions.[N].holding_lock_type
    string    持有的锁的具体类型。X 是排他锁，rec 是记录锁
  find_lock
    boolean    表示系统是否成功检测到死锁事件
  happen_time
    integer    死锁事件发生的 Unix 时间戳
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "find_lock": true,
  "happen_time": 1752111106000,
  "mysql_dead_lock": {
    "happen_time": 1752111106000,
    "mysql_transactions": [
      {
        "holding_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap",
        "holding_lock_index": "PRIMARY",
        "holding_lock_type": "X locks rec but not gap",
        "request_type": "statistics",
        "session_id": "96576368",
        "sql": "SELECT *\nFROM test1\nWHERE id = 2\nLIMIT 0, 50\nFOR UPDATE",
        "table": "`yyj_das_test`.`test1`",
        "thread_id": "20200294",
        "transaction_id": "70996",
        "waiting_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap waiting",
        "waiting_lock_index": "PRIMARY",
        "waiting_lock_type": "X locks rec but not gap waiting"
      },
      {
        "holding_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap",
        "holding_lock_index": "PRIMARY",
        "holding_lock_type": "X locks rec but not gap",
        "request_type": "statistics",
        "session_id": "96576422",
        "sql": "SELECT *\nFROM test1\nWHERE id = 1\nLIMIT 0, 50\nFOR UPDATE",
        "table": "`yyj_das_test`.`test1`",
        "thread_id": "20200308",
        "transaction_id": "70997",
        "waiting_lock": "index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap waiting",
        "waiting_lock_index": "PRIMARY",
        "waiting_lock_type": "X locks rec but not gap waiting"
      }
    ],
    "raw": "2025-07-10 09:31:46 140522909734656\n*** (1) TRANSACTION:\nTRANSACTION 70996, ACTIVE 12 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200294, OS thread handle 140522684937984, query id 96576368 100.125.13.72 root statistics\nSELECT *\nFROM test1\nWHERE id = 2\nLIMIT 0, 50\nFOR UPDATE\n\n*** (1) HOLDS THE LOCK(S):\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n\n\n*** (1) WAITING FOR THIS LOCK TO BE GRANTED:\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n\n\n*** (2) TRANSACTION:\nTRANSACTION 70997, ACTIVE 8 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200308, OS thread handle 140521527826176, query id 96576422 100.125.13.72 root statistics\nSELECT *\nFROM test1\nWHERE id = 1\nLIMIT 0, 50\nFOR UPDATE\n\n*** (2) HOLDS THE LOCK(S):\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n\n\n*** (2) WAITING FOR THIS LOCK TO BE GRANTED:\nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n\n*** WE ROLL BACK TRANSACTION (2)",
    "rollback_trx_id": "(2)",
    "time": "2025-07-10 09:31:46"
  }
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
