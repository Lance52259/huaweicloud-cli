# ListLtsSlowLogs

查询数据库慢日志信息，支持关键字、数据库表名等搜索功能。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/{{instance_id}}/slow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    **参数解释：**
    实例ID，可以调用“查询实例列表和详情-QueryingInstancesandDetails”接口获取。如果未申请实例，可以调用“创建实例-CreatingaDBInstance”接口创建。
    **约束限制：**
    不涉及。
    **取值范围：**
    不涉及。
    **默认取值：**
    不涉及。
  --end_time
    required    string    body    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **说明：**
    结束时间不能晚于当前时间。
  --limit
    required    integer    body    表示每次查询的日志条数，最大限制100条。
  --start_time
    required    string    body    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    **注意：**
    开始时间不得早于当前时间30天。
  --collection_keywords.[N]
    optional    array<string>    body    根据多个数据库表名关键字模糊搜索日志，表示匹配至少一个关键字。
    - 只支持关键字前缀模糊搜索，最多支持10个关键字。
    - 每个关键字最大长度不超过128个字符。
  --database_keywords.[N]
    optional    array<string>    body    根据多个数据库表名关键字模糊搜索日志，表示匹配至少一个关键字。
    - 只支持关键字前缀模糊搜索，最多支持10个关键字。
    - 每个关键字最大长度不超过64个字符。
  --keywords.[N]
    optional    array<string>    body    根据多个关键字搜索日志全文，表示同时匹配所有关键字。
    - 只支持关键字前缀模糊搜索，最多支持10个关键字。
    - 每个关键字最大长度不超过512个字符。
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数，下一次查询时需要使用，可从上一次查询的返回信息中获取。
    说明：当次查询从line_num的下一条日志开始查询，不包含当前line_num日志。
  --max_cost_time
    optional    integer    body    支持根据最大执行时间范围查找日志。
    单位：ms
  --min_cost_time
    optional    integer    body    支持根据最小执行时间范围查找日志。
    单位：ms
  --node_id
    optional    string    body    节点ID，取空值，表示查询实例下所有允许查询的节点。
    使用请参考《DDS API参考》的“查询实例列表和详情”响应消息表“nodes 数据结构说明”的“id”。
    允许查询的节点如下：
    - 集群实例下面的 shard节点
    - 副本集、单节点实例下面的所有节点
  --operate_type
    optional    string    body    语句类型，取空值，表示查询所有语句类型。
```

## 请求示例

1. 执行 `hcloud DDS ListLtsSlowLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListLtsSlowLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "collection_keywords": [
      {}
    ],
    "database_keywords": [
      {}
    ],
    "end_time": "value",
    "keywords": [
      {}
    ],
    "limit": 1,
    "line_num": "value",
    "max_cost_time": 1,
    "min_cost_time": 1,
    "node_id": "value",
    "operate_type": "value",
    "start_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ListLtsSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  slow_logs.[N].node_name
    string    节点名称。
  slow_logs.[N].node_id
    string    节点ID。
  slow_logs.[N].whole_message
    string    执行语句。
  slow_logs.[N].operate_type
    string    语句类型。
  slow_logs.[N].cost_time
    integer    执行时间。单位：ms
  slow_logs.[N].lock_time
    integer    等待锁时间。单位：us
  slow_logs.[N].docs_returned
    integer    返回的文档数。
  slow_logs.[N].docs_scanned
    integer    扫描的文档数。
  slow_logs.[N].database
    string    日志所属的数据库库名。
  slow_logs.[N].collection
    string    日志所属的数据库表名。
  slow_logs.[N].log_time
    string    日志产生时间，UTC时间。
    格式为“yyyy-mm-ddThh:mm:ssZ”。 其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  slow_logs.[N].line_num
    string    日志单行序列号
  slow_logs.[N].index_recommendation
    string    推荐的创建索引命令。使用此命令创建索引可优化该慢查询语句。如果结果为空，说明不需要推荐索引，或AI未识别出可优化的索引。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_logs": [
    {
      "collection": "testCollection",
      "cost_time": 60,
      "database": "testDb",
      "docs_returned": 0,
      "docs_scanned": 0,
      "line_num": "1595659490239433659",
      "lock_time": 10,
      "log_time": "2022-09-15T22:49:38.643000Z",
      "node_id": "dbd0b65ed0c34125a0b04d4e5ba67e66no02",
      "node_name": "Test_replica_node_2",
      "operate_type": "query",
      "whole_message": "{\"responseLength\": 230, \"ts\": {\"$date\": 1605480486800}, \"ninserted\": 1, \"locks\": {\"oplog\": {\"acquireCount\": {\"w\": 1}}, \"Global\": {\"acquireCount\": {\"r\": 3, \"w\": 2}}, \"Collection\": {\"acquireCount\": {\"w\": 2}}, \"Database\": {\"acquireCount\": {\"w\": 3}}}, \"numYield\": 0, \"ns\": \"geographySpace.tiles\"}"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
