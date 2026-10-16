# ListLtsErrorLogs

查询数据库错误日志信息。

- 云服务：DDS（DDS）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/{{instance_id}}/error-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“[查询实例列表和详情](x-wc://file=zh-cn_topic_0000001369935045.xml)”接口获取。如果未申请实例，可以调用“[创建实例](x-wc://file=zh-cn_topic_0000001369734929.xml)”接口创建。
  --end_time
    required    string    body    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。注：结束时间不能晚于当前时间。
  --limit
    required    integer    body    表示每次查询的日志条数，最大限制100条。
  --start_time
    required    string    body    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。注：开始时间不得早于当前时间30天。
  --keywords.[N]
    optional    array<string>    body    根据多个关键字搜索日志全文，表示同时匹配所有关键字。
    - 只支持关键字前缀模糊搜索，最多支持10个关键字。
    - 每个关键字最大长度不超过512个字符。
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数，下一页查询时需要使用，可从上一次查询的返回信息中获取。
    说明：当次查询从line_num的下一条日志开始查询，不包含当前line_num日志。
  --node_id
    optional    string    body    节点ID，取空值，表示查询实例下所有允许查询的节点。
    使用请参考《DDS API参考》的“查询实例列表和详情”响应消息表“nodes 数据结构说明”的“id”。允许查询的节点如下：
    - 集群实例下面的 shard节点
    - 副本集、单节点实例下面的所有节点
  --search_type
    optional    string    body    日志查询方式，需结合line_num使用, 以line_num的日志为起始点:
    - 取值"backwards"时，表示查询上一页limit大小的日志
    - 取值"forwards"时，表示查询下一页limit大小的日志
    - 不传默认"forwards"
  --severity
    optional    string    body    日志级别，取空值表示查询所有日志级别。
```

## 请求示例

1. 执行 `hcloud DDS ListLtsErrorLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDS ListLtsErrorLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "end_time": "value",
    "keywords": [
      {}
    ],
    "limit": 1,
    "line_num": "value",
    "node_id": "value",
    "search_type": "value",
    "severity": "value",
    "start_time": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud DDS ListLtsErrorLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  error_logs.[N].node_name
    string    节点名称。
  error_logs.[N].node_id
    string    节点ID。
  error_logs.[N].raw_message
    string    描述信息。
  error_logs.[N].severity
    string    日志级别。
  error_logs.[N].log_time
    string    日志产生时间，UTC时间。
    格式为“yyyy-mm-ddThh:mm:ssZ”。 其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  error_logs.[N].line_num
    string    日志单行序列号。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_logs": [
    {
      "line_num": "1595659490239433659",
      "log_time": "2023-01-09T12:55:39.398+0000",
      "node_id": "dbd0b65ed0c34125a0b04d4e5ba67e66no02",
      "node_name": "Test_replica_node_2",
      "raw_message": "W NETWORK  [ShardServerCatalogCacheLoader-214] Unable to reach primary for set shard_2",
      "severity": "Warning"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
