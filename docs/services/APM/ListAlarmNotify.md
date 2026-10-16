# ListAlarmNotify

查询单个告警的触发详情与历史。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/alarm/data/get-alarm-notify-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id，用于鉴权。
  --alarm_data_id
    required    integer    body    告警事件id。
  --region
    required    string    body    region英文名称。
  --page
    optional    integer    body    页码。
  --page_size
    optional    integer    body    每页数量。
```

## 请求示例

1. 执行 `hcloud APM ListAlarmNotify --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ListAlarmNotify --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_data_id": 1,
    "page": 1,
    "page_size": 1,
    "region": "value"
  }
}
```

```bash
hcloud APM ListAlarmNotify --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  front_alarm_notify_results.[N].id
    integer    告警通知id。
  front_alarm_notify_results.[N].gmt_create
    string    创建时间。
  front_alarm_notify_results.[N].notify_type
    string    通知类型。
  front_alarm_notify_results.[N].alarm_rule_id
    integer    告警规则id。
  front_alarm_notify_results.[N].template_id
    integer    模板id。
  front_alarm_notify_results.[N].alarm_data_event_id
    integer    关联事件id。
  front_alarm_notify_results.[N].notify_status
    boolean    通知结果。
  front_alarm_notify_results.[N].alarm_content
    string    通知内容。
  total_count
    integer    消息总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "front_alarm_notify_results": [
    {
      "alarm_content": "CPU0.017使用率为0.017",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 22:58:27",
      "id": 1741,
      "notify_status": false,
      "notify_type": "RECOVER",
      "template_id": 2
    },
    {
      "alarm_content": "CPU0.017使用率为0.017",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 22:58:26",
      "id": 1735,
      "notify_status": false,
      "notify_type": "RECOVER",
      "template_id": 2
    },
    {
      "alarm_content": "CPU0.017使用率为0.017",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 21:20:11",
      "id": 682,
      "notify_status": false,
      "notify_type": "RECOVER",
      "template_id": 2
    },
    {
      "alarm_content": "CPU0.021使用率为0.021",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 21:16:04",
      "id": 639,
      "notify_status": false,
      "notify_type": "ALARM",
      "template_id": 2
    }
  ],
  "total_count": 4
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
