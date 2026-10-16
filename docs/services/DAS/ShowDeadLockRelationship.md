# ShowDeadLockRelationship

获取死锁关系

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/dead-lock/get-dead-lock-relationship`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID
  --dead_lock_id
    required    string    query    死锁ID
  --end_time
    required    integer    query    结束时间戳 ms
  --start_time
    required    integer    query    开始时间戳 ms
```

## 请求示例

1. 执行 `hcloud DAS ShowDeadLockRelationship --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ShowDeadLockRelationship --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "dead_lock_id": "value",
    "end_time": 1,
    "start_time": 1
  }
}
```

```bash
hcloud DAS ShowDeadLockRelationship --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  process_list.[N].spid
    string    服务进程ID
  process_list.[N].process_id
    string    会话ID
  process_list.[N].host_name
    string    主机名称
  process_list.[N].login_name
    string    用户名称
  process_list.[N].log_used
    integer    任务使用的日志空间
  process_list.[N].sql
    string    SQL语句
  resource_list.[N].lock_label
    string    死锁标签（keylock、objectlock、ridlock、pagelock、compilelock）
  resource_list.[N].db_id
    string    数据库ID
  resource_list.[N].db_name
    string    数据库名称
  resource_list.[N].index_name
    string    索引名（仅keylock展示）
  resource_list.[N].associated_object_id
    string    关联对象ID
  resource_list.[N].object_name
    string    对象名称，死锁名称
  resource_list.[N].lock_mode
    string    锁模式
  resource_list.[N].owner_list.[N].process_id
    string    会话ID
  resource_list.[N].owner_list.[N].spid
    string    服务进程ID
  resource_list.[N].owner_list.[N].lock_mode
    string    锁模式
  resource_list.[N].waiter_list.[N].process_id
    string    会话ID
  resource_list.[N].waiter_list.[N].spid
    string    服务进程ID
  resource_list.[N].waiter_list.[N].lock_mode
    string    锁模式
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
"string"
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
