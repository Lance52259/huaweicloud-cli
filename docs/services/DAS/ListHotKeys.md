# ListHotKeys

查询GeminiDB Redis实例的历史热key排行列表，支持按QPS（qps）和流量（traffic）两个统计维度筛选，返回Top 1000排行。同一key出现多次时进行MAX聚合。仅支持GeminiDB Redis引擎。

- 云服务：DAS（DAS）
- 接口版本：v3
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/big-key-hot-key/hot-keys`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。en-us：英文。zh-cn：中文。
  --instance_id
    required    string    path    实例ID
  --end_at
    required    integer    query    结束时间（毫秒时间戳）
  --start_at
    required    integer    query    开始时间（毫秒时间戳）
  --stat_type
    required    string    query    统计维度。qps-按QPS，traffic-按流量
  --asc
    optional    boolean    query    是否升序，默认false（降序）
  --db_id
    optional    string    query    数据库ID过滤
  --key_name
    optional    string    query    key名称过滤（模糊匹配）
  --key_types
    optional    array<string>    query    key类型过滤（多选）。取值：string、hash、list、zset、set、stream、exhash
  --limit
    optional    integer    query    每页条数，默认20，最大1000
  --offset
    optional    integer    query    偏移量，默认0
  --sort_field
    optional    string    query    排序字段。qps/traffic_in/traffic_out，默认qps
```

## 请求示例

1. 执行 `hcloud DAS ListHotKeys --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DAS ListHotKeys --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "asc": true,
    "db_id": "value",
    "end_at": 1,
    "key_name": "value",
    "key_types": [
      "value1"
    ],
    "limit": 1,
    "offset": 1,
    "sort_field": "value",
    "start_at": 1,
    "stat_type": "value"
  }
}
```

```bash
hcloud DAS ListHotKeys --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  success
    boolean    请求是否成功
  error_code
    string    错误码，请求成功时为空
  error_msg
    string    错误描述，请求成功时为空
  data.total
    integer    总记录数
  data.key_list.[N].name
    string    key名称
  data.key_list.[N].type
    string    key类型。取值：string、hash、list、zset、set、stream、exhash
  data.key_list.[N].command
    string    最新执行命令
  data.key_list.[N].qps
    integer    QPS值
  data.key_list.[N].traffic_in
    integer    入口流量（字节/秒）
  data.key_list.[N].traffic_out
    integer    出口流量（字节/秒）
  data.key_list.[N].db_id
    string    DB ID
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "data": {
    "key_list": [
      {
        "command": "GET",
        "db_id": "0",
        "name": "user:session:123",
        "qps": 5000,
        "traffic_in": 1048576,
        "traffic_out": 2097152,
        "type": "string"
      }
    ],
    "total": 1000
  },
  "error_code": null,
  "error_msg": null,
  "success": true
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
