# ShowDeadLockTopology

获取死锁拓扑图数据

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/connections/{{connection_id}}/dead-lock-topology`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --connection_id
    required    string    path    数据库用户ID。用户使用数据库账号与数据库建立的连接ID。
  --dead_lock_id
    required    string    query    死锁的ID值
```

## 请求示例

```bash
hcloud DAS ShowDeadLockTopology --cli-profile=profileName --project_id=value --connection_id=value --dead_lock_id=value
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  meta.dead_lock_id
    string    死锁唯一标识
  meta.instance_id
    string    实例ID
  meta.project_id
    string    项目ID
  meta.occur_time
    integer    死锁的发生时间，Unix 毫秒时间戳
  meta.total_transactions_in_cycle
    integer    死锁的事务总数
  meta.total_transactions_returned
    integer    本次实际返回的事务数
  meta.truncated
    boolean    是否裁剪（>10 事务只返回 10 个）
  transactions.[N].transaction_id
    string    事务ID
  transactions.[N].thread_id
    integer    线程ID
  transactions.[N].rollback_target
    boolean    是否被回滚
  transactions.[N].sql
    string    SQL语句
  transactions.[N].table
    string    操作的表名
  transactions.[N].operator
    string    操作类型
  transactions.[N].row_lock_count
    integer    行锁数量
  transactions.[N].undo_log_entries
    integer    Undo日志条数
  locks.[N].lock_id
    string    锁节点唯一标识
  locks.[N].transaction_id
    string    事务节点唯一标识
  locks.[N].index_name
    string    索引名字
  locks.[N].lock_type
    string    锁类型
  locks.[N].lock_mode
    string    锁模式
  locks.[N].lock_status
    string    锁状态
  locks.[N].space_id
    integer    表空间ID
  locks.[N].page_no
    integer    页号
  locks.[N].heap_no
    integer    堆号
  locks.[N].table_name
    string    操作的表名
  locks.[N].primary_key
    boolean    是否主键索引
  locks.[N].locked_data.[N].field_index
    integer    字段序号
  locks.[N].locked_data.[N].hex
    string    十六进制原始值
  locks.[N].locked_data.[N].decoded
    string    可读解码值
  locks.[N].locked_data.[N].column_name
    string    列名
  locks.[N].unknown
    boolean    是否未知锁
  edges.[N].source
    string    起始节点唯一标识
  edges.[N].target
    string    终点节点唯一标识
  edges.[N].type
    string    关系类型
  conflict_groups.[N].group_id
    string    冲突组唯一标识
  conflict_groups.[N].waiting_lock_id
    string    等待锁节点唯一标识
  conflict_groups.[N].granted_lock_id
    string    持有锁节点唯一标识
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "conflict_groups": [
    "string"
  ],
  "edges": [
    "string"
  ],
  "locks": [
    "string"
  ],
  "meta": "string",
  "transactions": [
    "string"
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
