# ShowMetaLockSnapshot

查询元数据锁快照

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/instance/query-meta-lock-snapshot`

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
    required    integer    query    元数据锁快照ID
  --db_name
    optional    string    query    数据库名称
  --lock_status
    optional    string    query    锁状态
  --lock_type
    optional    string    query    锁类型
  --table_name
    optional    string    query    表名
  --thread_id
    optional    string    query    线程ID
```

## 请求示例

1. 执行 `hcloud DAS ShowMetaLockSnapshot --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowMetaLockSnapshot --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "connection_id": "value",
    "project_id": "value"
  },
  "query": {
    "db_name": "value",
    "id": 1,
    "lock_status": "value",
    "lock_type": "value",
    "table_name": "value",
    "thread_id": "value"
  }
}
```

```bash
hcloud DAS ShowMetaLockSnapshot --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  infos.[N].lock_id
    string    MDL锁ID
  infos.[N].thread_id
    string    线程ID
  infos.[N].lock_status
    string    MDL锁状态
  infos.[N].lock_mode
    string    MDL锁等待模式
  infos.[N].lock_type
    string    MDL锁等待信息
  infos.[N].lock_duration
    string    MDL锁等待持续时间
  infos.[N].table_schema
    string    库表schema信息
  infos.[N].table_name
    string    表名称
  infos.[N].user
    string    用户名称
  infos.[N].time
    string    MDL锁等待时间
  infos.[N].block_number
    integer    MDL锁等待阻塞数量
  infos.[N].wait_number
    integer    MDL锁等待数量
  infos.[N].host
    string    主机
  infos.[N].db_name
    string    数据库名称
  infos.[N].command
    string    MDL锁等待SQL语句
  infos.[N].state
    string    MDL锁等待状态
  infos.[N].info
    string    MDL锁等待额外信息
  infos.[N].sql_limit_rule
    string    关联的SQL限流规则
  infos.[N].trx_exec_time
    string    事务执行时间
  infos.[N].block_process_info.[N].id
    string    会话ID
  infos.[N].block_process_info.[N].user
    string    用户
  infos.[N].block_process_info.[N].host
    string    连接库的IP和port
  infos.[N].block_process_info.[N].db
    string    数据库
  infos.[N].block_process_info.[N].command
    string    当前执行的命令
  infos.[N].block_process_info.[N].time
    string    会话运行时间
  infos.[N].block_process_info.[N].state
    string    执行状态
  infos.[N].block_process_info.[N].info
    string    执行的SQL
  infos.[N].block_process_info.[N].trx_duration
    string    事务持续时间
  infos.[N].wait_process_info.[N].id
    string    会话ID
  infos.[N].wait_process_info.[N].user
    string    用户
  infos.[N].wait_process_info.[N].host
    string    连接库的IP和port
  infos.[N].wait_process_info.[N].db
    string    数据库
  infos.[N].wait_process_info.[N].command
    string    当前执行的命令
  infos.[N].wait_process_info.[N].time
    string    会话运行时间
  infos.[N].wait_process_info.[N].state
    string    执行状态
  infos.[N].wait_process_info.[N].info
    string    执行的SQL
  infos.[N].wait_process_info.[N].trx_duration
    string    事务持续时间
  count
    integer    MDL锁总数量
  wait_lock_count
    integer    等待锁的会话的数量
  hold_lock_count
    integer    持有锁的会话的数量
  time_greater_than_count
    integer    等锁时间大于阈值的会话的数量
  lock_wait_threshold_second
    integer    MDL锁等待时间阈值
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
