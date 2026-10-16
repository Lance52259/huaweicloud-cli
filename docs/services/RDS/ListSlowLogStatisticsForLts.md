# ListSlowLogStatisticsForLts

查询实例慢日志的统计数据。

- 云服务：RDS（RDS）
- 接口版本：v3
- 请求方式：`POST /v3.1/{{project_id}}/instances/{{instance_id}}/slow-logs/statistics`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --X-Language
    optional    string    header    语言。默认en-us。
  --instance_id
    required    string    path    实例ID。
  --end_time
    required    string    body    结束时间，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。只能查询当前时间前一个月内的慢日志。
  --start_time
    required    string    body    开始日期，格式为“yyyy-mm-ddThh:mm:ssZ”。
    其中，T指某个时间的开始；Z指时区偏移量，例如北京时间偏移显示为+0800。
  --database
    optional    string    body    数据库名称。
  --limit
    optional    integer    body    每页多少条记录（查询结果），取值范围是1~100，不填时默认为10。
  --offset
    optional    integer    body    索引位置，偏移量。默认为0，表示从第一条数据开始查询。
  --order
    optional    string    body    排序顺序。默认desc。
  --sort
    optional    string    body    指定排序字段。"executeTime"，表示按照执行时间降序排序。字段为空或传入其他值，表示按照执行次数降序排序。
  --type
    optional    string    body    语句类型，取空值，表示查询所有语句类型。
```

## 请求示例

1. 执行 `hcloud RDS ListSlowLogStatisticsForLts --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud RDS ListSlowLogStatisticsForLts --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "database": "value",
    "end_time": "value",
    "limit": 1,
    "offset": 1,
    "order": "value",
    "sort": "value",
    "start_time": "value",
    "type": "value"
  },
  "path": {
    "instance_id": "value",
    "project_id": "value"
  }
}
```

```bash
hcloud RDS ListSlowLogStatisticsForLts --cli-profile=profileName --cli-jsonInput=request.json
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
      "client_ip": "100.*.*.247",
      "count": "9 (100.00%)",
      "database": "test_db",
      "lock_time": "0.00000 s",
      "query_sample": "SELECT sleep(N) LIMIT N, N;",
      "rows_examined": 0,
      "rows_sent": 1,
      "time": "3.00018 s",
      "type": "SELECT",
      "users": "root"
    }
  ],
  "total_count": 1
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
