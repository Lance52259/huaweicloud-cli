# ListMetadataLocks

查询元数据锁列表。
目前仅支持MySQL实例。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/metadata-locks`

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
  --database
    optional    string    query    数据库名称
  --table
    optional    string    query    表名
  --thread_id
    optional    string    query    会话ID
```

## 请求示例

1. 执行 `hcloud DAS ListMetadataLocks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListMetadataLocks --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "database": "value",
    "db_user_id": "value",
    "table": "value",
    "thread_id": "value"
  }
}
```

```bash
hcloud DAS ListMetadataLocks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  metadata_locks.[N].thread_id
    string    会话ID
  metadata_locks.[N].lock_status
    string    锁状态，取值为PENDING和GRANTED，分别表示等待锁和持有锁。
  metadata_locks.[N].lock_mode
    string    加锁模式，取值为MDL_SHARED 、MDL_EXCLUSIVE 、MDL_SHARED_READ、MDL_SHARED_WRITE等。
  metadata_locks.[N].lock_type
    string    锁类型，取值为Table metadata lock、Schema metadata lock、Tablespace lock、Global read lock，分别表示表元数据锁、库元数据锁、表空间锁、全局读锁。
  metadata_locks.[N].lock_duration
    string    锁范围，取值为MDL_STATEMENT、MDL_TRANSACTION、MDL_EXPLICIT，分别表示语句级别、事务级别、global级别
  metadata_locks.[N].table_schema
    string    锁所在的数据库，对于部分Global read lock级别的元数据锁，该值为空。
  metadata_locks.[N].table_name
    string    表名
  metadata_locks.[N].user
    string    用户
  metadata_locks.[N].time
    string    时间
  metadata_locks.[N].host
    string    主机
  metadata_locks.[N].database
    string    会话所在的数据库
  metadata_locks.[N].command
    string    命令
  metadata_locks.[N].state
    string    状态
  metadata_locks.[N].sql
    string    SQL语句
  metadata_locks.[N].trx_exec_time
    string    事务执行时间
  metadata_locks.[N].block_process.[N].id
    string    会话ID
  metadata_locks.[N].block_process.[N].user
    string    用户
  metadata_locks.[N].block_process.[N].host
    string    主机
  metadata_locks.[N].block_process.[N].database
    string    数据库
  metadata_locks.[N].block_process.[N].command
    string    命令
  metadata_locks.[N].block_process.[N].time
    string    会话持续时间
  metadata_locks.[N].block_process.[N].state
    string    状态
  metadata_locks.[N].block_process.[N].sql
    string    SQL语句
  metadata_locks.[N].block_process.[N].trx_executed_time
    string    事务持续时间
  metadata_locks.[N].wait_process.[N].id
    string    会话ID
  metadata_locks.[N].wait_process.[N].user
    string    用户
  metadata_locks.[N].wait_process.[N].host
    string    主机
  metadata_locks.[N].wait_process.[N].database
    string    数据库
  metadata_locks.[N].wait_process.[N].command
    string    命令
  metadata_locks.[N].wait_process.[N].time
    string    会话持续时间
  metadata_locks.[N].wait_process.[N].state
    string    状态
  metadata_locks.[N].wait_process.[N].sql
    string    SQL语句
  metadata_locks.[N].wait_process.[N].trx_executed_time
    string    事务持续时间
  count
    integer    元数据锁数量
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "count": 1,
  "metadata_locks": [
    {
      "block_process": [],
      "command": "Sleep",
      "database": "test_zyr",
      "host": "das server",
      "lock_duration": "MDL_TRANSACTION",
      "lock_mode": "MDL_SHARED_READ",
      "lock_status": "GRANTED",
      "lock_type": "Table metadata lock",
      "sql": null,
      "state": "",
      "table_name": "test2",
      "table_schema": "test_zyr",
      "thread_id": "4096619",
      "time": "40",
      "trx_exec_time": "341",
      "user": "root",
      "wait_process": []
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
