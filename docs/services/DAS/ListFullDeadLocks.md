# ListFullDeadLocks

获取完整死锁列表

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/get-full-dead-lock-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --end_at
    required    integer    query    结束时间戳（ms）
  --page_num
    required    integer    query    当前页
  --page_size
    required    integer    query    分页大小
  --start_at
    required    integer    query    开始时间戳（ms）
```

## 请求示例

1. 执行 `hcloud DAS ListFullDeadLocks --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListFullDeadLocks --skeleton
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
hcloud DAS ListFullDeadLocks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  full_dead_lock_list.[N].happen_time
    integer    发生时间（ms）
  full_dead_lock_list.[N].dead_lock_id
    string    死锁ID
  full_dead_lock_list.[N].mysql_dead_lock.raw
    string    原始死锁内容
  full_dead_lock_list.[N].mysql_dead_lock.happen_time
    integer    发生时间（ms）
  full_dead_lock_list.[N].mysql_dead_lock.rollback_trx_id
    string    回滚事务ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].session_id
    string    会话ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].thread_id
    string    线程ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].request_type
    string    请求类型
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].transaction_id
    string    事务ID
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].table
    string    涉及表
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].waiting_lock
    string    等待锁
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].waiting_lock_index
    string    等待锁索引名
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].waiting_lock_type
    string    等待锁索引类型
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].holding_lock
    string    持有锁
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].holding_lock_index
    string    持有锁索引
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].holding_lock_type
    string    持有锁索引类型
  full_dead_lock_list.[N].mysql_dead_lock.mysql_transactions.[N].sql
    string    SQL语句
  total
    integer    总数
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
