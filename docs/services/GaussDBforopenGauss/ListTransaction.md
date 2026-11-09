# ListTransaction

查询数据库实例节点的实时事务列表。

- 云服务：GaussDBforopenGauss（GaussDBforopenGauss）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/transactions/list`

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
    required    string    body    **参数解释**:
    组件ID，仅支持非日志类型的CN或DN节点。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --node_id
    required    string    body    **参数解释**:
    节点ID，仅支持非日志类型的CN或DN节点。
    **约束限制**:
    不涉及。
    **取值范围**:
    不涉及。
    **默认取值**:
    不涉及。
  --limit
    optional    integer    body    **参数解释**:
    查询结果的事务最大个数。
    **约束限制**:
    不涉及。
    **取值范围**:
    [1，100]。
    **默认取值**:
    默认为10。
  --offset
    optional    integer    body    **参数解释**:
    查询结果的事务起始页码。
    **约束限制**:
    不涉及。
    **取值范围**:
    [0，2^31-1]。
    **默认取值**:
    默认为0（偏移0条数据，表示从第一条数据开始查询）。
  --transaction_query_info.client_addrs.[N]
    optional    array<string>    body    **参数解释**:
    用户发起事务请求的客户端地址。
    **约束限制**:
    不涉及。
  --transaction_query_info.datnames.[N]
    optional    array<string>    body    **参数解释**:
    数据库名。
    **约束限制**:
    不涉及。
  --transaction_query_info.exec_time
    optional    string    body    **参数解释**:
    事务执行时长，单位：秒。
    **约束限制**:
    不涉及。
    **取值范围**:
    非负整数。
    **默认取值**:
    0
  --transaction_query_info.usenames.[N]
    optional    array<string>    body    **参数解释**:
    用户名。
    **约束限制**:
    不涉及。
  --transaction_query_info.xlog_quantity
    optional    string    body    **参数解释**:
    事务xlog日志大小：单位byte。
    **约束限制**:
    不涉及。
    **取值范围**:
    非负整数。
    **默认取值**:
    0
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud GaussDBforopenGauss ListTransaction --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforopenGauss ListTransaction --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "component_id": "dn_6001",
    "limit": 10,
    "node_id": "42cbf784585e419d9eb33c005f4ced94no14",
    "offset": 0,
    "transaction_query_info": {
      "client_addrs": [
        {}
      ],
      "datnames": [
        {}
      ],
      "exec_time": 1000,
      "usenames": [
        {}
      ],
      "xlog_quantity": 999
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
hcloud GaussDBforopenGauss ListTransaction --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total
    integer    **参数解释**:
    查到的事务数量。
    **取值范围**:
    不涉及。
  rows.[N].sessionid
    integer    **参数解释**:
    事务ID。
    **取值范围**:
    不涉及。
  rows.[N].pid
    integer    **参数解释**:
    线程ID。
    **取值范围**:
    不涉及。
  rows.[N].query_id
    integer    **参数解释**:
    SQL查询ID。
    **取值范围**:
    不涉及。
  rows.[N].datname
    string    **参数解释**:
    数据库。
    **取值范围**:
    不涉及。
  rows.[N].client_addr
    string    **参数解释**:
    用户发起事务请求的客户端地址。
    **取值范围**:
    不涉及。
  rows.[N].client_port
    integer    **参数解释**:
    用户发起事务请求的客户端端口。
    **取值范围**:
    不涉及。
  rows.[N].usename
    string    **参数解释**:
    用户名。
    **取值范围**:
    不涉及。
    **取值范围**:
    不涉及。
  rows.[N].query
    string    **参数解释**:
    查询的SQL语句。
    **取值范围**:
    不涉及。
  rows.[N].backend_start
    string    **参数解释**:
    会话开始时间。
    **取值范围**:
    不涉及。
  rows.[N].xact_start
    string    **参数解释**:
    事务开始时间。
    **取值范围**:
    不涉及。
  rows.[N].application_name
    string    **参数解释**:
    应用名称。
    **取值范围**:
    不涉及。
  rows.[N].state
    string    **参数解释**:
    事务状态。
    **取值范围**:
    不涉及。
  rows.[N].state_change
    string    **参数解释**:
    事务变更时间。
    **取值范围**:
    不涉及。
  rows.[N].query_start
    string    **参数解释**:
    查询开始时间。
    **取值范围**:
    不涉及。
  rows.[N].waiting
    string    **参数解释**:
    是否等待。
    **取值范围**:
    不涉及。
  rows.[N].unique_sql_id
    integer    **参数解释**:
    归一化ID。
    **取值范围**:
    不涉及。
  rows.[N].top_xid
    string    **参数解释**:
    顶层事务ID。
  rows.[N].current_xid
    string    **参数解释**:
    当前事务ID。
    **取值范围**:
    不涉及。
  rows.[N].exec_time
    string    **参数解释**:
    事务执行时长。
    **取值范围**:
    不涉及。
  rows.[N].xlog_quantity
    integer    **参数解释**:
    事务xlog量。
    **取值范围**:
    不涉及。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "rows": [
    {
      "application_name": "gsql",
      "backend_start": "2023-12-11 15:10:21.553063+08",
      "client_addr": "127.0.0.1",
      "client_port": 60256,
      "current_xid": "0",
      "datname": "postgres",
      "exec_time": "232",
      "pid": 140625211029248,
      "query": "start transaction isolation level repeatable read;",
      "query_id": 0,
      "query_start": "2023-12-11 15:10:29.671267+08",
      "sessionid": 25347,
      "state": "idle in transaction",
      "state_change": "2023-12-11 15:10:29.671345+08",
      "top_xid": "0",
      "unique_sql_id": 0,
      "usename": "root",
      "waiting": "f",
      "xact_start": "2023-12-11 15:10:29.671267+08",
      "xlog_quantity": 0
    }
  ],
  "total": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
