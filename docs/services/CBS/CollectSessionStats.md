# CollectSessionStats

获取用户会话统计信息。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/qabots/{{qabot_id}}/requests/session-stats`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --end_time
    optional    string    query    查询的结束时间，long，UTC时间，默认值为当前时间的毫秒数。
  --interval
    optional    string    query    统计周期目前支持month,week,day。
  --start_time
    optional    string    query    查询的起始时间，long，UTC时间，默认值为0。
  --time_zone
    optional    string    query    请求所在时区，例如：中国东八区为"+08:00"；美国西五区为"-05:00"；默认为"UTC"。
```

## 请求示例

1. 执行 `hcloud CBS CollectSessionStats --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS CollectSessionStats --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  },
  "query": {
    "end_time": "value",
    "interval": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud CBS CollectSessionStats --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval
    string    统计周期目前支持year、month、week、day。
  time_zone
    string    所在时区，默认为"utc"。例如：中国东八区为"+08:00"；美国西五区为"-05:00"。
  total.session_count
    integer    会话总数。
  total.user_count
    integer    独立用户个数。
  total.avg_request_count
    number    平均会话轮数，保留小数点后三位。
  total.avg_session_time
    number    平均会话时长，保留小数点后三位。
  intervals.[N].start
    string    间隔周期开始时间。
  intervals.[N].session_count
    integer    间隔周期会话总数。
  intervals.[N].user_count
    integer    间隔周期独立用户个数。
  intervals.[N].avg_request_count
    number    间隔周期平均会话轮数，保留小数点后三位。
  intervals.[N].avg_session_time
    number    间隔周期平均会话时长，保留小数点后三位。
  startutc
    integer    统计开始的utc时间。
  endutc
    integer    统计结束的utc时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endutc": 1613720965417,
  "interval": "day",
  "intervals": [
    {
      "avg_request_count": 3.5,
      "avg_session_time": 157500,
      "session_count": 8,
      "start": "2021-02-14",
      "user_count": 1
    },
    {
      "avg_request_count": 2,
      "avg_session_time": 2000,
      "session_count": 1,
      "start": "2021-02-15",
      "user_count": 1
    },
    {
      "avg_request_count": 1.319,
      "avg_session_time": 14646.018,
      "session_count": 113,
      "start": "2021-02-19",
      "user_count": 4
    }
  ],
  "startutc": 1613059200000,
  "time_zone": "+08:00",
  "total": {
    "avg_request_count": 1.467,
    "avg_session_time": 23909.836,
    "session_count": 122,
    "user_count": 4
  }
}
```
### 错误响应示例（HTTP 400）

```json
{
  "error_code": "CBS.0021",
  "error_msg": "request parameter error"
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
