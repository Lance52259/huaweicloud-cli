# ShowFullDeadLockList

获取全量死锁信息

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/show-fulldeadlock-list`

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
  --end_at
    required    integer    query    结束时间
  --start_at
    required    integer    query    开始时间
  --page_num
    optional    integer    query    当前页数
  --page_size
    optional    integer    query    每页返回数量，默认10
```

## 请求示例

1. 执行 `hcloud DAS ShowFullDeadLockList --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowFullDeadLockList --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_at": 1,
    "page_num": 1,
    "page_size": 1,
    "start_at": 1
  }
}
```

```bash
hcloud DAS ShowFullDeadLockList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    死锁数量
  full_deadlock_list.[N].happen_time
    integer    死锁事件发生的 Unix 时间戳（毫秒级）
  full_deadlock_list.[N].mysql_deadlock.raw
    string    死锁事件详细信息
  full_deadlock_list.[N].mysql_deadlock.happen_time
    integer    死锁事件发生的 Unix 时间戳（毫秒级）
  full_deadlock_list.[N].mysql_deadlock.rollback_trx_id
    string    MySQL InnoDB 引擎在检测到死锁后，会自动选择一个事务进行回滚以解除死锁。
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].table
    string    表
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].sql
    string    具体sql
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].session_id
    string    会话id
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].thread_id
    string    线程id
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].request_type
    string    请求类型
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].transaction_id
    string    内部事务id
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].waiting_lock
    string    事务正在等待的锁的描述
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].waiting_lock_index
    string    锁针对的索引
  full_deadlock_list.[N].mysql_deadlock.mysql_transactions.[N].waiting_lock_type
    string    锁类型
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "full_deadlock_list": [
    {
      "happen_time": 1752111106615,
      "mysql_deadlock": {
        "happen_time": 1752111106615,
        "mysql_transactions": [
          {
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
        "raw": "Transactions deadlock detected, dumping detailed information.\n*** (1) TRANSACTION: \nTRANSACTION 70996, ACTIVE 12 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200294, OS thread handle 140522684937984, query id 96576368 100.*.*.* root statistics\nSELECT *\nFROM test1\nWHERE id = 2\nLIMIT 0, 50\nFOR UPDATE\n*** (1) HOLDS THE LOCK(S): \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n*** (1) WAITING FOR THIS LOCK TO BE GRANTED: \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70996 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n*** (2) TRANSACTION: \nTRANSACTION 70997, ACTIVE 8 sec starting index read\nmysql tables in use 1, locked 1\nLOCK WAIT 3 lock struct(s), heap size 1128, 2 row lock(s)\nMySQL thread id 20200308, OS thread handle 140521527826176, query id 96576422 100.*.*.* root statistics\nSELECT *\nFROM test1\nWHERE id = 1\nLIMIT 0, 50\nFOR UPDATE\n*** (2) HOLDS THE LOCK(S): \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap\nRecord lock, heap no 3 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000002; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603f1; asc     \u0026  ;;\n 3: len 4; hex 0000001f; asc     ;;\n*** (2) WAITING FOR THIS LOCK TO BE GRANTED: \nRECORD LOCKS space id 8 page no 4 n bits 72 index PRIMARY of table `yyj_das_test`.`test1` trx id 70997 lock_mode X locks rec but not gap waiting\nRecord lock, heap no 2 PHYSICAL RECORD: n_fields 4; compact format; info bits 0\n 0: len 4; hex 00000001; asc     ;;\n 1: len 6; hex 000000002315; asc     # ;;\n 2: len 7; hex 020000012603ce; asc     \u0026  ;;\n 3: len 4; hex 0000002a; asc    *;;\n*** WE ROLL BACK TRANSACTION (2)\n",
        "rollback_trx_id": "(2)"
      }
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
