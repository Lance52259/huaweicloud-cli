# CollectReplyRates

指定领域获取指定时间范围内的问题答复率，支持按周期统计。
如果领域未指定则表示获取所有领域的问题答复率。

- 云服务：CBS（CBS）
- 接口版本：v1
- 请求方式：`GET /v1/{{project_id}}/qabots/{{qabot_id}}/requests/reply-rates`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --project_id
    required    string    path    项目ID。若命令中未输入，将根据认证信息获取指定区域的父级项目ID，或使用当前配置项中的cli-project-id
  --qabot_id
    required    string    path    qabot编号，UUID格式。
  --domain
    optional    string    query    所属领域。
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

1. 执行 `hcloud CBS CollectReplyRates --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud CBS CollectReplyRates --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "path": {
    "project_id": "value",
    "qabot_id": "value"
  },
  "query": {
    "domain": "value",
    "end_time": "value",
    "interval": "value",
    "start_time": "value",
    "time_zone": "value"
  }
}
```

```bash
hcloud CBS CollectReplyRates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  interval
    string    统计周期目前支持year、month、week、day。
    调用失败时无此字段。
  time_zone
    string    所在时区，例如：中国东八区为"+08:00"；美国西五区为"-05:00";默认为"UTC"。
    调用失败时无此字段。
  total.question_count
    integer    用户提问总数。
  total.direct_count
    integer    直接回答个数。
  total.recommend_count
    integer    推荐回答个数。
  total.notmatch_count
    integer    未匹配个数。
  total.direct_rate
    number    直接回答比率，保留小数点后三位。
  total.recommend_rate
    number    推荐回答比率，保留小数点后三位。
  total.notmatch_rate
    number    未匹配比率，保留小数点后三位。
  total.dialog_count
    integer    多轮对话次数。
  total.dialog_rate
    number    多轮对话比例。
  total.invalid_count
    integer    无效问题次数。
  total.invalid_rate
    number    无效问题比例。
  total.chat_count
    integer    闲聊匹配次数。
  total.chat_rate
    number    闲聊比例。
  intervals.[N].start
    string    间隔周期开始时间。
  intervals.[N].question_count
    integer    间隔周期用户提问总数。
  intervals.[N].direct_count
    integer    间隔周期直接回答个数。
  intervals.[N].recommend_count
    integer    间隔周期推荐回答个数。
  intervals.[N].notmatch_count
    integer    间隔周期未匹配个数。
  intervals.[N].invalid_count
    integer    间隔周期无效问题个数。
  intervals.[N].chat_count
    integer    间隔周期闲聊匹配个数。
  intervals.[N].direct_rate
    number    间隔周期直接回答比率，保留小数点后三位。
  intervals.[N].recommend_rate
    number    间隔周期推荐回答比率，保留小数点后三位。
  intervals.[N].notmatch_rate
    number    间隔周期未匹配比率，保留小数点后三位。
  intervals.[N].chat_rate
    number    间隔周期闲聊匹配比率，保留小数点后三位。
  intervals.[N].invalid_rate
    number    间隔周期无效问题比率，保留小数点后三位。
  intervals.[N].dialog_count
    integer    多轮会话次数。
  intervals.[N].dialog_rate
    number    多轮会话比例。
  startutc
    integer    统计开始的utc时间。
  endutc
    integer    统计结束的utc时间。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "endutc": 1613720547615,
  "interval": "day",
  "intervals": [
    {
      "chat_count": 0,
      "chat_rate": 0,
      "dialog_count": 0,
      "dialog_rate": 0,
      "direct_count": 7,
      "direct_rate": 0.25,
      "invalid_count": 0,
      "invalid_rate": 0,
      "notmatch_count": 21,
      "notmatch_rate": 0.75,
      "question_count": 28,
      "recommend_count": 0,
      "recommend_rate": 0,
      "start": "2021-02-14"
    },
    {
      "chat_count": 0,
      "chat_rate": 0,
      "dialog_count": 0,
      "dialog_rate": 0,
      "direct_count": 0,
      "direct_rate": 0,
      "invalid_count": 0,
      "invalid_rate": 0,
      "notmatch_count": 2,
      "notmatch_rate": 1,
      "question_count": 2,
      "recommend_count": 0,
      "recommend_rate": 0,
      "start": "2021-02-15"
    },
    {
      "chat_count": 0,
      "chat_rate": 0,
      "dialog_count": 2,
      "dialog_rate": 0.013,
      "direct_count": 79,
      "direct_rate": 0.53,
      "invalid_count": 2,
      "invalid_rate": 0.013,
      "notmatch_count": 62,
      "notmatch_rate": 0.416,
      "question_count": 149,
      "recommend_count": 4,
      "recommend_rate": 0.027,
      "start": "2021-02-19"
    }
  ],
  "startutc": 1613059200000,
  "time_zone": "+08:00",
  "total": {
    "chat_count": 0,
    "chat_rate": 0,
    "dialog_count": 2,
    "dialog_rate": 0.011,
    "direct_count": 86,
    "direct_rate": 0.48,
    "invalid_count": 2,
    "invalid_rate": 0.011,
    "notmatch_count": 85,
    "notmatch_rate": 0.475,
    "question_count": 179,
    "recommend_count": 4,
    "recommend_rate": 0.022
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
