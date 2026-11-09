# UpdateInstanceParam

修改DDM实例参数。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`PUT /v3/{{project_id}}/instances/{{instance_id}}/configurations`

## 参数说明

### 全局参数

支持的全局参数见 [README.md 的全局参数章节](../../README.md#全局参数)。

### 操作参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语种，默认中文。中文:zh-cn;英文:en-us
  --instance_id
    required    string    path    DDM实例ID
  --values.bind_table
    optional    string    body    用于描述多个拆分表的内在数据关联性，用于告知优化器在处理join时，把join下推到MySQL层执行。格式为:[{tb.col1,tb2.col2},{tb.col2,tb3.col1},...]。
  --values.character_set_server
    optional    string    body    DDM服务端字符集，如果需要存储emoji表情符号，请选择utf8mb4,并设置RDS字符集也为utf8mb4。修改DDM服务端字符集时，DDM服务端字符序必须同步修改为对应类型的值。
  --values.collation_server
    optional    string    body    DDM服务端字符序。修改DDM服务端字符序时，DDM服务端字符集必须同步修改为对应类型的值。
  --values.concurrent_execution_level
    optional    string    body    逻辑表扫描时的分片并发执行级别: DATA_NODE: 分库间并行扫描，同一分库内各分片串行扫描;RDS_INSTANCE: RDS实例间并行扫描，同一RDS实例内各分片串行扫描;PHY_TABLE: 各物理分片全部并行扫描。
  --values.connection_idle_timeout
    optional    string    body    服务器关闭连接之前等待连接活动的秒数，以秒为单位，取值范围为60-28800，默认值28800，表示服务器关闭连接之前等待28800秒后，关闭连接。
  --values.enable_table_recycle
    optional    string    body    是否开启表回收站。
  --values.insert_to_load_data
    optional    string    body    insert 常量值使用load data执行。
  --values.live_transaction_timeout_on_shutdown
    optional    string    body    在途事务等待时间窗口，以秒为单位，取值范围为0-100，默认值为1，表示服务器关闭前端连接之前等待1秒后关闭连接。
  --values.long_query_time
    optional    string    body    记录慢查询的最小秒数,以秒为单位，取值范围为0.01-10，默认值为1，表示如果sql执行大于等于1秒就定义为慢sql。
  --values.max_allowed_packet
    optional    string    body    包或任何生成的中间字符串的最大值。包缓冲区初始化为net_buffer_length字节，但需要时可以增长到max_allowed_packet字节。该值默认很小，以捕获大的（可能是错误的）数据包。该值必须设置为1024的倍数。取值范围为1024~1073741824，默认值为16777216。
  --values.max_backend_connections
    optional    string    body    允许每个DDM节点同时连接RDS的最大客户端总数。0为默认值标识符,实际值等于(RDS的最大连接数-20)/DDM节点数。取值范围为0-10000000。
  --values.max_connections
    optional    string    body    允许同时连接的客户端总数。与后端RDS规格及数量有关。以个数为单位，取值范围为10-40000，默认值为20000，表示允许同时连接的客户端总数不能超过40000。
  --values.min_backend_connections
    optional    string    body    允许每个DDM节点同时连接RDS的最小客户端总数。默认值为10。取值范围为0-10000000。
  --values.not_from_pushdown
    optional    string    body    是否强制下推查询语句中不含from的语句。
  --values.seconds_behind_master
    optional    string    body    主从rds节点延迟时间阈值，以秒为单位，取值范围为0-7200，默认值为30，表示主rds与从rds之间的数据同步时间值不能超过30秒，如果超过30s，读数据指令就不走当前读节点。
  --values.sql_audit
    optional    string    body    开启或关闭SQL审计。
  --values.sql_execute_timeout
    optional    string    body    SQL执行超时秒数，以秒为单位，取值范围为100-28800，默认值28800，表示sql执行大于等于28800秒超时。
  --values.support_ddl_binlog_hint
    optional    string    body    DDL语句添加binlog hint。
  --values.transaction_policy
    optional    string    body    XA：XA 事务，保证原子性，保证可见性；FREE：允许多写，不保证原子性，无性能损耗；NO_DTX：单分片事务。
  --values.ultimate_optimize
    optional    string    body    开启或关闭优化器中的极致下推优化功能。
```

## 请求示例

1. **获取操作参数JSON骨架**

执行 `hcloud DDM UpdateInstanceParam --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM UpdateInstanceParam --skeleton
```

2. **按照参数描述填写并保存JSON文件**

打开JSON骨架文件，根据其中的参数描述信息填写需要传递的参数值，填写完成后删除描述信息只保留JSON，保存文件：

```json
{
  "body": {
    "values": {
      "bind_table": "[{tb.col1,tb2.col2},{tb.col2,tb3.col1}]",
      "character_set_server": "gbk",
      "collation_server": "utf8_unicode_ci",
      "concurrent_execution_level": "RDS_INSTANCE",
      "connection_idle_timeout": "28800",
      "enable_table_recycle": "OFF",
      "insert_to_load_data": "OFF",
      "live_transaction_timeout_on_shutdown": "1",
      "long_query_time": "1",
      "max_allowed_packet": "16777216",
      "max_backend_connections": "1000",
      "max_connections": "20000",
      "min_backend_connections": "10",
      "not_from_pushdown": "OFF",
      "seconds_behind_master": "30",
      "sql_audit": "OFF",
      "sql_execute_timeout": "28800",
      "support_ddl_binlog_hint": "OFF",
      "transaction_policy": "XA",
      "ultimate_optimize": "OFF"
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
hcloud DDM UpdateInstanceParam --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。

## 响应结构

成功响应（HTTP 200）字段：

```text
  nodeList
    string    节点列表。
  needRestart
    boolean    是否需要重启实例。
  jobId
    string    任务id。
  configId
    string    参数组id。
  configName
    string    参数组名称。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "configId": null,
  "configName": null,
  "jobId": "9fe84a77-6a6b-4b03-9a3e-db910a548657",
  "needRestart": "false",
  "nodeList": null
}
```
### 错误响应示例（HTTP 400）

```json
{
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```
### 错误响应示例（HTTP 500）

```json
{
  "errCode": "DBS.200412",
  "externalMessage": "Server failure."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
