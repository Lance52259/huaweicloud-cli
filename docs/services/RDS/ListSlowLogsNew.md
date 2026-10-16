# ListSlowLogsNew

查询数据库慢日志。(与原v3接口相比修改offset,符合华为云服务开放 API遵从性规范3.0)

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`GET /v3.1/{{project_id}}/instances/{{instance_id}}/slowlog`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言
  --instance_id
    required    string    path    实例ID。
  --end_date
    required    string    query    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。只能查询当前时间前一个月内的慢日志。
  --start_date
    required    string    query    开始日期，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --limit
    optional    integer    query    每页多少条记录，取值范围是1~100，不填时默认为10。
  --offset
    optional    integer    query    索引位置，偏移量。从第一条数据偏移offset条数据后开始查询，默认为0（偏移0条数据，表示从第一条数据开始查询），必须为数字，不能为负数。
  --type
    optional    string    query    语句类型，取空值，表示查询所有语句类型。
```

## 请求示例

1. 执行 `hcloud RDS ListSlowLogsNew --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSlowLogsNew --skeleton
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
    "start_date": "value",
    "type": "value"
  }
}
```

```bash
hcloud RDS ListSlowLogsNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

spec 中缺少成功响应结构信息，请补充后重新生成。

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "slow_log_list": [
    {
      "client_ip": "192.*.*.1",
      "count": "1",
      "database": "mysql",
      "lock_time": "0.00003 s",
      "query_sample": "INSERT INTO time_zone_name (Name, Time_zone_id) VALUES (N, @time_zone_id);",
      "rows_examined": "0",
      "rows_sent": "0",
      "start_time": "2018-08-06T10:41:14",
      "time": "1.04899 s",
      "type": "INSERT",
      "users": "root"
    }
  ],
  "total_record": 1
}
```
### 错误响应示例（HTTP default）

```json
{
  "error_code": "DBS.200022",
  "error_msg": "实例名称已存在。"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
