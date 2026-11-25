# ListRealTimeSessionsUseOpsTunnel

查询数据库实例节点的实时会话列表。（紧急通道）

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/real-time-session-use-ops-tunnel`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    **参数解释**:
    语言。
    **约束限制**:
    不涉及。
    **取值范围**:
    - zh-cn 
    - en-us
    
    **默认取值**:
    en-us
  --instance_id
    required    string    path    **参数解释**:
    实例ID，此参数是用户创建实例的唯一标识。
    **约束限制**:
    不涉及。
    **取值范围**:
    只能由英文字母、数字组成，且长度为36个字符。
    **默认取值**:
    不涉及。
  --component_id
    required    string    body    **参数解释**：
    组件ID。
    **约束限制**：
    仅支持非日志类型的CN或DN节点。
    **取值范围**：
    不涉及。
    **默认取值**:
    不涉及。
  --node_id
    required    string    body    **参数解释**：
    节点ID。
    **约束限制**：
    仅支持非日志类型的CN或DN节点。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --query_info.client_ip
    optional    string    body    **参数解释**：
    客户端IP。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --query_info.database_name
    optional    string    body    **参数解释**：
    数据库名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --query_info.user_name
    optional    string    body    **参数解释**：
    用户名称。
    **约束限制**：
    不涉及。
    **取值范围**：
    不涉及。
    **默认取值**：
    不涉及。
  --support_local
    optional    boolean    body    **参数解释**：
    是否展示本地会话。
    **约束限制**：
    不涉及。
    **取值范围**：
    - true：展示本地会话
    - false：不展示本地会话
    
    **默认取值**:
    false。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ListRealTimeSessionsUseOpsTunnel --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListRealTimeSessionsUseOpsTunnel --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "component_id": "52c25e148a4a48c293b66ca95565719cno14",
    "node_id": "cn_5001",
    "query_info": {
      "client_ip": "11.10.0.96",
      "database_name": "db1",
      "user_name": "user1"
    },
    "support_local": false
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

3. **使用JSON文件调用API**

使用保存后的 JSON 文件作为输入发起调用：

```bash
hcloud GaussDBforopenGauss ListRealTimeSessionsUseOpsTunnel --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  sessions.[N].session_id
    string    **参数解释**：
    会话ID。
    **取值范围**：
    不涉及。
  sessions.[N].pid
    string    **参数解释**：
    线程ID。
    **取值范围**：
    不涉及。
  sessions.[N].unique_sql_id
    string    **参数解释**：
    SQL ID。
    **取值范围**：
    不涉及。
  sessions.[N].database_name
    string    **参数解释**：
    数据库名称。
    **取值范围**：
    不涉及。
  sessions.[N].client_ip
    string    **参数解释**：
    客户端IP。
    **取值范围**：
    不涉及。
  sessions.[N].user_name
    string    **参数解释**：
    用户名称。
    **取值范围**：
    不涉及。
  sessions.[N].wait
    string    **参数解释**：
    是否等待。
    **取值范围**：
    不涉及。
  sessions.[N].block_session
    string    **参数解释**：
    阻塞会话。
    **取值范围**：
    不涉及。
  sessions.[N].wait_event
    string    **参数解释**：
    等待事件。
    **取值范围**：
    不涉及。
  sessions.[N].state
    string    **参数解释**：
    状态。
    **取值范围**：
    不涉及。
  sessions.[N].query_runtime
    string    **参数解释**：
    语句执行时长。
    **取值范围**：
    不涉及。
  sessions.[N].query
    string    **参数解释**：
    SQL文本。
    **取值范围**：
    不涉及。
  sessions.[N].back_end_start
    integer    **参数解释**：
    会话开始时间。
    **取值范围**：
    不涉及。
  sessions.[N].transaction_start
    integer    **参数解释**：
    事务开始时间。
    **取值范围**：
    不涉及。
  sessions.[N].query_start
    integer    **参数解释**：
    语句开始时间。
    **取值范围**：
    不涉及。
  sessions.[N].application_name
    string    **参数解释**：
    应用名称。
    **取值范围**：
    不涉及。
  sessions.[N].exec_time
    string    **参数解释**：
    会话执行时长（单位：秒）。
    **取值范围**：
    不涉及。
  sessions.[N].trans_num
    string    **参数解释**：
    会话建立事务的数量。
    **取值范围**：
    不涉及。
  sessions.[N].rollback_num
    string    **参数解释**：
    会话中事务回滚的次数。
    **取值范围**：
    不涉及。
  sessions.[N].sql_num
    string    **参数解释**：
    会话执行的sql数。
    **取值范围**：
    不涉及。
  sessions.[N].client_port
    string    **参数解释**：
    客户端用于与后台通讯的TCP端口号，如果使用Unix套接字，则为-1。
    **取值范围**：
    不涉及。
  sessions.[N].server_port
    string    **参数解释**：
    服务端用于通讯的TCP端口号，如果使用Unix套接字，则为-1。
    **取值范围**：
    不涉及。
  sessions.[N].query_id
    string    **参数解释**：
    会话执行的sql数。
    **取值范围**：
    不涉及。
  sessions.[N].transaction_time_cost
    string    **参数解释**：
    当前用户上一次执行的事务持续时间。
    **取值范围**：
    不涉及。
  sessions.[N].trace_id
    string    **参数解释**：
    驱动传入的trace id，用于标识应用的一次请求。
    **取值范围**：
    不涉及。
  sessions.[N].global_session_id
    string    **参数解释**：
    当前用户上次执行的全局会话ID。
    **取值范围**：
    不涉及。
  sessions.[N].top_transaction_id
    string    **参数解释**：
    当前用户上次执行的顶层事务ID。
    **取值范围**：
    不涉及。
  sessions.[N].current_transaction_id
    string    **参数解释**：
    当前用户上次执行的事务ID。
    **取值范围**：
    不涉及。
  sessions.[N].xlog_quantity_pretty
    string    **参数解释**：
    当前用户上次执行的事务使用的XLOG量，易读格式。
    **取值范围**：
    不涉及。
  sessions.[N].wait_status
    string    **参数解释**：
    实例线程等待状态。
    **取值范围**：
    不涉及。
  sessions.[N].lwt_id
    string    **参数解释**：
    实例线程的轻量级线程号。
    **取值范围**：
    不涉及。
  sessions.[N].thread_name
    string    **参数解释**：
    实例线程名。
    **取值范围**：
    不涉及。
  sessions.[N].lock_mode
    string    **参数解释**：
    实例等锁模式。
    **取值范围**：
    不涉及。
  sessions.[N].parent_session_id
    string    **参数解释**：
    实例父会话ID。
    **取值范围**：
    不涉及。
  sessions.[N].smp_id
    string    **参数解释**：
    实例并行线程的ID。
    **取值范围**：
    不涉及。
  sessions.[N].lock_tag
    string    **参数解释**：
    实例线程正等待获取的锁的信息。
    **取值范围**：
    不涉及。
  sessions.[N].component_name
    string    **参数解释**：
    组件名称。
    **取值范围**：
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "sessions": [
    {
      "application_name": "gsql",
      "back_end_start": 1690448618645,
      "block_session": "",
      "client_ip": "23.100.74.131",
      "database_name": "postgres",
      "exec_time": "97",
      "pid": "140623987341056",
      "query": "select pg_sleep(100);",
      "query_runtime": "00:00:22.641774",
      "query_start": 1690448618689,
      "rollback_num": "0",
      "session_id": "725",
      "sql_num": "0",
      "state": "active",
      "trans_num": "0",
      "transaction_start": 1690448618689,
      "unique_sql_id": "3545025713",
      "user_name": "root",
      "wait": "f",
      "wait_event": "none"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
