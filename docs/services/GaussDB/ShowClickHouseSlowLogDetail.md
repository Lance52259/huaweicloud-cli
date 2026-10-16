# ShowClickHouseSlowLogDetail

获取内核慢日志信息。

- 云服务：GaussDB（GaussDB）
- 接口版本：v3
- 请求方式：`POST /v3/{{project_id}}/instances/{{instance_id}}/clickhouse/slow-logs`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    请求语言类型。默认en-us。
    取值范围：
    - en-us
    - zh-cn
  --instance_id
    required    string    path    ClickHouse实例ID，严格匹配UUID规则。
  --end_time
    required    string    body    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --limit
    required    integer    body    查询记录数。
  --node_id
    required    string    body    实例节点ID。
  --start_time
    required    string    body    开始时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    
    其中，T指某个时间的开始；Z指时区偏移量，例如偏移1个小时显示为+0100。
  --database
    optional    string    body    数据库名。
  --line_num
    optional    string    body    日志单行序列号，第一次查询时不需要此参数，后续分页查询时需要使用，可从上次查询的返回信息中获取。
  --operate_type
    optional    string    body    慢日志操作类型。
```

## 请求示例

1. 执行 `hcloud GaussDB ShowClickHouseSlowLogDetail --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud GaussDB ShowClickHouseSlowLogDetail --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database": "value",
    "end_time": "value",
    "limit": 1,
    "line_num": "value",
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
hcloud GaussDB ShowClickHouseSlowLogDetail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  slow_log_list.[N].node_id
    string    ClickHouse实例节点ID。
  slow_log_list.[N].time
    string    数据库语句执行时间。
  slow_log_list.[N].lock_time
    string    数据库语句等待锁时间。
  slow_log_list.[N].rows_sent
    integer    数据库语句执行结果行数。
  slow_log_list.[N].rows_examined
    integer    数据库语句扫描行数。
  slow_log_list.[N].database
    string    所属数据库名。
  slow_log_list.[N].users
    string    执行语句账号。
  slow_log_list.[N].query_sample
    string    数据库执行语句。
  slow_log_list.[N].type
    string    数据库语句类型。
  slow_log_list.[N].client_ip
    string    IP地址。
  slow_log_list.[N].start_time
    string    数据库语句发生时间。
  slow_log_list.[N].line_num
    string    日志单行序列号，第一次查询时不需要此参数，后续分页查询时需要使用，可从上次查询的返回信息中获取。
  slow_log_list.[N].count
    string    慢日志数量。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_log_list": [
    {
      "client_ip": "10.1.1.60",
      "database": "user_center",
      "line_num": "1669344916000",
      "node_id": "941d21130b3c4899ad1a752a0945befdno07",
      "query_sample": "sleep (N);",
      "rows_examined": "50",
      "rows_sent": "10",
      "start_time": "2023-08-28T08:22:13.591394+08:00",
      "time": "0.000143s",
      "type": "1700755200000",
      "users": "admin"
    }
  ]
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```
### 错误响应示例（HTTP 500）

```json
{
  "error_code": "DBS.280292",
  "error_msg": "数据库用户名非法"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
