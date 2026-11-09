# ListWaitEvent

查询数据库实例节点的等待事件列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/wait-event-list`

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
  --node_id
    required    string    body    **参数解释**:
    节点ID，仅支持包含有CN或DN（主、备）组件的节点。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    body    **参数解释**:
    查询记录数。
    **约束限制**:
    不能为负数。
    **取值范围**:
    [1，100]。
    **默认取值**:
    默认为10。
  --offset
    optional    integer    body    **参数解释**:
    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询。
    **约束限制**:
    必须为数字，不能为负数。
    **取值范围**:
    不涉及。
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --order_fields.[N].[N]
    optional    array<string>    body    **参数解释**:
    排序字段列表。第一个值为需要排序字段，第二个值为排序方式。
    **约束限制**:
    不涉及。
  --system
    optional    boolean    body    **参数解释**:
    是否查询系统用户。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.block_count
    optional    integer    body    **参数解释**:
    阻塞当前会话的会话数。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.block_session_id
    optional    string    body    **参数解释**:
    阻塞当前会话的会话ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.database_name
    optional    string    body    **参数解释**:
    数据库名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.query_id
    optional    string    body    **参数解释**:
    SQL查询ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.session_id
    optional    string    body    **参数解释**:
    会话ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.state
    optional    string    body    **参数解释**:
    该会话当前整体状态。
    **约束限制**:
    不涉及。
    **取值范围**:
    -active：后台正在执行一个查询。
    -idle：后台正在等待一个新的客户端命令。
    -idle in transaction：后台在事务中，但事务中没有语句在执行。
    -fastpath function call：后台正在执行一个fast-path函数。
    -disabled：如果后台禁用track_activities，则事务显示此状态。
    **默认取值**:
    不涉及。
  --wait_event_query_info.unique_sql_id
    optional    string    body    **参数解释**:
    唯一的SQL ID。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.user_name
    optional    string    body    **参数解释**:
    用户名称。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.wait_event
    optional    string    body    **参数解释**:
    等待事件。
    参见“开发指南 > 系统表和系统视图 > 系统视图 > 其他系统视图 > PG_THREAD_WAIT_STATUS”中的wait_event字段。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.wait_status
    optional    string    body    **参数解释**:
    等待状态。
    参见“开发指南 > 系统表和系统视图 > 系统视图 > 其他系统视图 > PG_THREAD_WAIT_STATUS”中的wait_status列表。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --wait_event_query_info.waiting
    optional    string    body    **参数解释**:
    是否在等待状态。
    **约束限制**:
    不涉及。
    **取值范围**:
    -t：是。
    -f：否。
    **默认取值**:
    不涉及。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ListWaitEvent --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListWaitEvent --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "limit": 0,
    "node_id": "1fafb3b79c4b41cdb2f8ecd90a80ba5eno14",
    "offset": 10,
    "order_fields": [
      {}
    ],
    "system": false,
    "wait_event_query_info": {
      "block_count": 35,
      "block_session_id": 139933937362640,
      "database_name": "core",
      "query_id": 53432423,
      "session_id": 139933937362688,
      "state": "",
      "unique_sql_id": 324123423,
      "user_name": "admin",
      "wait_event": "ShmemIndexLock",
      "wait_status": "wait cmd",
      "waiting": "t"
    }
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
hcloud GaussDBforopenGauss ListWaitEvent --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    等待事件的总数量。
    **取值范围**:
    不涉及。
  rows.[N].session_id
    string    **参数解释**:
    会话ID。
    **取值范围**:
    不涉及。
  rows.[N].pid
    string    **参数解释**:
    线程ID。
    **取值范围**:
    不涉及。
  rows.[N].wait_event
    string    **参数解释**:
    等待事件。
    参见“开发指南 > 系统表和系统视图 > 系统视图 > 其他系统视图 > PG_THREAD_WAIT_STATUS”中的wait_event字段。
    **取值范围**:
    不涉及。
  rows.[N].wait_status
    string    **参数解释**:
    等待状态。
    参见“开发指南 > 系统表和系统视图 > 系统视图 > 其他系统视图 > PG_THREAD_WAIT_STATUS”中的等待状态列表。
    **取值范围**:
    不涉及。
  rows.[N].database_name
    string    **参数解释**:
    数据库名称。
    **取值范围**:
    不涉及。
  rows.[N].user_name
    string    **参数解释**:
    用户名称。
    **取值范围**:
    不涉及。
  rows.[N].client_addr
    string    **参数解释**:
    客户端地址。
    **取值范围**:
    不涉及。
  rows.[N].client_port
    string    **参数解释**:
    客户端用于与后台通讯的TCP端口号。
    **取值范围**:
    不涉及。
  rows.[N].session_time
    string    **参数解释**:
    会话持续时间，单位：秒。
    **取值范围**:
    不涉及。
  rows.[N].xact_start
    string    **参数解释**:
    会话开始时间。
    **取值范围**:
    不涉及。
  rows.[N].transaction_time
    string    **参数解释**:
    事务持续时间，单位秒。
    **取值范围**:
    不涉及。
  rows.[N].query_start
    string    **参数解释**:
    查询开始时间。
    **取值范围**:
    不涉及。
  rows.[N].state_change
    string    **参数解释**:
    上次状态改变的时间。
    **取值范围**:
    不涉及。
  rows.[N].query_time
    string    **参数解释**:
    查询持续时间，单位秒。
    **取值范围**:
    不涉及。
  rows.[N].backend_start
    string    **参数解释**:
    会话开始时间。
    **取值范围**:
    不涉及。
  rows.[N].waiting
    string    **参数解释**:
    是否在等待锁。
    **取值范围**:
    不涉及。
  rows.[N].lockmode
    string    **参数解释**:
    （等待获取的）锁模式。
    **取值范围**:
    不涉及。
  rows.[N].block_sessionid
    string    **参数解释**:
    阻塞会话ID。
    **取值范围**:
    不涉及。
  rows.[N].block_count
    string    **参数解释**:
    阻塞会话数。
    **取值范围**:
    不涉及。
  rows.[N].unique_sql_id
    string    **参数解释**:
    归一化SQL ID。
    **取值范围**:
    不涉及。
  rows.[N].query_id
    string    **参数解释**:
    查询 ID。
    **取值范围**:
    不涉及。
  rows.[N].query
    string    **参数解释**:
    SQL文本。
    **取值范围**:
    不涉及。
  rows.[N].current_xid
    string    **参数解释**:
    当前事务ID。
    **取值范围**:
    不涉及。
  rows.[N].top_xid
    string    **参数解释**:
    顶层事务ID。
    **取值范围**:
    不涉及。
  rows.[N].xlog_quantity
    string    **参数解释**:
    事务当前使用的XLOG量，单位为字节。
    **取值范围**:
    不涉及。
  rows.[N].state
    string    **参数解释**:
    该会话当前总体状态。
    **取值范围**:
    -active：后台正在执行一个查询。
    -idle：后台正在等待一个新的客户端命令。
    -idle in transaction：后台在事务中，但事务中没有语句在执行。
    -fastpath function call：后台正在执行一个fast-path函数。
    -disabled：如果后台禁用track_activities，则事务显示此状态。
  rows.[N].application_name
    string    **参数解释**:
    应用名称。
    **取值范围**:
    不涉及。
  rows.[N].connection_info
    string    **参数解释**:
    连接信息。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rows": [
    {
      "application_name": "application name",
      "backend_start": "1725842790",
      "block_count": "30",
      "block_sessionid": "324324234",
      "client_addr": "172.122.130.11",
      "client_port": "50856",
      "connection_info": "{\"driver_name\":\"libpq\",\"driver_version\":\"(GaussDB Kernel 505.2.1 build 22cc96d0) compiled at 2024-11-27 02:07:13 commit 10063 last mr 20829 release\"}",
      "current_xid": "32434234",
      "database_name": "core",
      "lockmode": "table lock",
      "pid": "34234233",
      "query": "select pg_sleep(300);",
      "query_id": "32432423",
      "query_start": "1725842790",
      "query_time": "300",
      "session_id": "23412432",
      "session_time": "300",
      "state": "active",
      "state_change": "1725842790",
      "top_xid": "32432432",
      "transaction_time": "300",
      "unique_sql_id": "23432423",
      "user_name": "root",
      "wait_event": "ShmemIndexLock",
      "wait_status": "relation",
      "waiting": "f",
      "xact_start": "1725842790",
      "xlog_quantity": "142344343"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
