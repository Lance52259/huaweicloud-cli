# ListRedisSlowLogs

查询GeminiDB(for Redis)数据库慢日志信息，支持日志关键字搜索。

- 云服务：GaussDBforNoSQL（GaussDBforNoSQL）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/redis/instances/{{instance_id}}/slow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    实例ID，可以调用“查询实例列表和详情”接口获取。如果未申请实例，可以调用“创建实例”接口创建。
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
    - 最多支持10个关键字。
    - 每个关键字最大长度不超过512个字符。
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数，下一次查询时需要使用，可从上一次查询的返回信息中获取。
    说明：当次查询从line_num的下一条日志开始查询，不包含当前line_num日志。
  --max_cost_time
    optional    number    body    支持根据最大执行时间范围查找日志。单位：ms
  --min_cost_time
    optional    number    body    支持根据最小执行时间范围查找日志。单位：ms
  --node_id
    optional    string    body    节点ID，取空值，表示查询实例下所有允许查询的节点。
    具体取值请参考查询实例列表和详情接口"ListInstances"中nodes字段数据结构说明的“id”。
  --operate_type
    optional    string    body    语句类型，取空值，表示查询所有语句类型。支持查询的所有语句类型如下（以"|"分割）：
    set|get|del|incr|incrby|incrbyfloat|decr|decrby|getset|append|mget|keys|setnx|setex|psetex|delvx|mset|
    msetnx|getrange|substr|setrange|strlen|exists|expire|pexpire|expireat|pexpireat|ttl|pttl|persist|type|
    scanx|pksetexat|sort|hdel|hset|hget|hgetall|hexists|hincrby|hincrbyfloat|hkeys|hlen|hmget|hmset|hsetnx|
    hstrlen|hvals|hscan|hscanx|pkhscanrange|pkhrscanrange|lindex|linsert|llen|lpop|lpush|lpushx|lrange|lrem|
    lset|ltrim|rpop|rpoplpush|rpush|rpushx|zadd|zcard|zscan|zincrby|zrange|zrevrange|zrangebyscore|
    zrevrangebyscore|zcount|zrem|zunionstore|zinterstore|zrank|zrevrank|zscore|zrangebylex|zrevrangebylex|
    zlexcount|zremrangebyrank|zremrangebyscore|zremrangebylex|zpopmax|zpopmin|sadd|spop|scard|smembers|sscan|
    srem|sunion|sunionstore|sinter|sinterstore|sismember|sdiff|sdiffstore|smove|srandmember|bitset|bitget|
    bitcount|bitpos|bitop|bitfield|pfadd|pfcount|pfmerge|geoadd|georadiusbymember|georadius|geohash|geodist|
    geopos|xadd|xack|xgroup|xdel|xtrim|xlen|xrange|xrevrange|xclaim|xpending|xinfo|xread|xreadgroup|
```

## 请求示例

1. 执行 `hcloud GaussDBforNoSQL ListRedisSlowLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDBforNoSQL ListRedisSlowLogs --skeleton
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
hcloud GaussDBforNoSQL ListRedisSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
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
    number    执行时间。单位：ms
  slow_logs.[N].log_time
    string    日志产生时间，UTC时间。
    格式为“yyyy-mm-ddThh:mm:ssZ”。 其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  slow_logs.[N].line_num
    string    日志单行序列号
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_logs": [
    {
      "cost_time": 60.12,
      "line_num": "1595659490239433659",
      "log_time": "2022-09-15T22:49:38.643000Z",
      "node_id": "dbd0b65ed0c34125a0b04d4e5ba67e66no02",
      "node_name": "test_worker_node_1",
      "operate_type": "set",
      "whole_message": "GqKc6_S"
    }
  ]
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
