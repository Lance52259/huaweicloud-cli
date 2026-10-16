# ShowErrorLog

查询数据库错误日志

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/error-log`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
  --end_time
    required    string    query    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
    只能查询当前时间前一个月内的错误日志。结束时间不能晚于当前时间。
  --start_time
    required    string    query    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。其中，T指某个时间的开始，Z指时区偏移量，例如北京时间偏移显示为+0800。开始时间不得早于当前时间31天。
  --limit
    optional    integer    query    查询记录数。取值范围[1, 100]，默认10 （表示默认返回10条数据）。
    - limit 与 offset的和需要满足小于等于2000的条件。
  --node_id
    optional    string    query    节点ID，取空值，表示查询实例下所有允许查询的节点。
  --offset
    optional    integer    query    索引位置，偏移量。取值范围为 [0, 1999]。
    从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询）
    - 必须为数字，不能为负数。
  --type
    optional    string    query    语句类型，取空值，表示查询所有语句类型，也可指定如下日志类型：
    - Warning
    - Error
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ShowErrorLog --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ShowErrorLog --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_time": "value",
    "limit": 1,
    "node_id": "value",
    "offset": 1,
    "start_time": "value",
    "type": "value"
  }
}
```

```bash
hcloud GaussDBforNoSQL ShowErrorLog --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_count
    integer    总记录数。
  error_log_list.[N].node_name
    string    节点名称。
  error_log_list.[N].level
    string    日志级别。
  error_log_list.[N].time
    string    发生时间，UTC时间。
  error_log_list.[N].content
    string    日志内容。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "error_log_list": [
    {
      "content": "W NETWORK  [LogicalSessionCacheReap] Unable to reach primary for set replica",
      "level": "WARNING",
      "node_name": "Test_replica_node_2",
      "time": "2020-12-15T08:53:01.868+0000"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
