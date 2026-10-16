# ListSlowLogs

查询指定时间段内在DDM实例上执行过的慢sql相关信息。

- 云服务：DDM（DDM）
- 接口版本：v1
- 请求方式：`GET /v3/{{project_id}}/instances/{{instance_id}}/slow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --instance_id
    required    string    path    DDM实例ID。
  --end_date
    required    string    query    结束时间，UTC time，精确到毫秒。结束时间与开始时间，间隔不能超过7天。
  --start_date
    required    string    query    开始时间，UTC time，精确到毫秒。
  --limit
    optional    integer    query    分页参数：每页多少条。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0。取值必须为数字，且不能为负数。
```

## 请求示例

1. 执行 `hcloud DDM ListSlowLogs --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud DDM ListSlowLogs --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "instance_id": "value",
    "project_id": "value"
  },
  "query": {
    "end_date": "value",
    "limit": 1,
    "offset": 1,
    "start_date": "value"
  }
}
```

```bash
hcloud DDM ListSlowLogs --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  total_record
    integer    DDM慢sql日志条数。
  slow_log_list.[N].users
    string    执行慢sql的DDM账号名称。
  slow_log_list.[N].database
    string    慢sql所属逻辑库的名称。
  slow_log_list.[N].query_sample
    string    慢sql执行语法。
  slow_log_list.[N].log_time
    string    DDM慢sql开始执行时间。
  slow_log_list.[N].time
    string    慢sql的执行时长，精确到毫秒。
  slow_log_list.[N].shards
    string    逻辑库物理分片名称。
  slow_log_list.[N].node_id
    string    节点ID。
  slow_log_list.[N].rows_examined
    string    慢sql影响行数。
  slow_log_list.[N].host
    string    客户端ip，该IP地址可能涉及个人数据，建议用户依据实际IP地址的敏感性做查询后脱敏处理。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_log_list": [
    {
      "database": "test1",
      "host": "192.168.16.18",
      "log_time": "2021-04-26T02:40:21",
      "node_id": "xxxxdf30140a4bc7b6ff1ad8ba37f0ceno09",
      "query_sample": "select id, sleep(3) from test",
      "rows_examined": "4",
      "shards": "test1_0000",
      "time": "12002",
      "users": "testddm"
    }
  ],
  "total_record": 2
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
  "errCode": "DBS.280001",
  "externalMessage": "Parameter error."
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
