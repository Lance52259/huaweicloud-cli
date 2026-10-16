# ListAlarmData

查询系统中存在的告警。

- 云服务：APM（APM）
- 接口版本：v1
- 请求方式：`POST /v1/apm2/openapi/alarm/data/get-alarm-data-list`

## 参数说明

### 系统参数

支持的系统参数见 [model-params.md](../../model-params.md)。

### API 参数

```text
  --x-business-id
    required    integer    header    应用id。
  --business_id
    required    integer    body    应用id。
  --alarm_end_time
    optional    string    body    告警结束时间。
  --alarm_level
    optional    string    body    告警级别 
    COMMON：轻微  CRITICAL：严重。
  --alarm_start_time
    optional    string    body    告警开始时间。
  --app_name
    optional    string    body    组件环境名称。
  --collector_id
    optional    integer    body    采集器id。
  --env_list.[N]
    optional    array<integer>    body    环境集合。
  --ip_address
    optional    string    body    实例ip地址。
  --keyword
    optional    string    body    关键字。
  --monitor_item_id
    optional    integer    body    监控项id。
  --page
    optional    integer    body    页码。
  --page_size
    optional    integer    body    每页数量。
  --region
    optional    string    body    region英文名称。
  --status
    optional    string    body    告警状态 
    RECOVER：已恢复 ABNORMAL：异常 ALERT：告警中。
```

## 请求示例

1. 执行 `hcloud APM ListAlarmData --skeleton` 获取请求参数的 JSON 文件骨架：

```bash
hcloud APM ListAlarmData --skeleton
```

2. 根据骨架填写参数值后保存为 `request.json`（含 path/query/body 分区），通过 `--cli-jsonInput` 传入：

```json
{
  "body": {
    "alarm_end_time": "value",
    "alarm_level": "value",
    "alarm_start_time": "value",
    "app_name": "value",
    "business_id": 1,
    "collector_id": 1,
    "env_list": [
      {}
    ],
    "ip_address": "value",
    "keyword": "value",
    "monitor_item_id": 1,
    "page": 1,
    "page_size": 1,
    "region": "value",
    "status": "value"
  }
}
```

```bash
hcloud APM ListAlarmData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**：需要通过 `configure set --cli-profile=profileName` 配置好认证、区域等参数；`profileName` 为 `default` 时可省略。
> 更多配置项参考 [system_commands.md 的 configure set 章节](../../system_commands.md#configure-set)。

## 响应结构

成功响应（HTTP 200）字段：

```text
  alarm_data_list.[N].id
    integer    告警通知id。
  alarm_data_list.[N].gmt_create
    string    创建时间。
  alarm_data_list.[N].region_alarm_event_id
    integer    region中事件的id。
  alarm_data_list.[N].business_name
    string    应用名称。
  alarm_data_list.[N].app_name
    string    组件名称。
  alarm_data_list.[N].version_number
    integer    版本。
  alarm_data_list.[N].alarm_rule_type
    string    告警规则类别。
  alarm_data_list.[N].gmt_modify
    string    修改时间。
  alarm_data_list.[N].process_unit
    string    处理单元。
  alarm_data_list.[N].region
    string    区域名称。
  alarm_data_list.[N].instance_id
    integer    实例id。
  alarm_data_list.[N].ip_address
    string    实例ip地址。
  alarm_data_list.[N].instance_name
    string    实例名称。
  alarm_data_list.[N].env_id
    integer    环境id。
  alarm_data_list.[N].business_id
    integer    应用id。
  alarm_data_list.[N].template_id
    integer    模板id。
  alarm_data_list.[N].alarm_rule_id
    integer    告警规则id。
  alarm_data_list.[N].monitor_item_id
    integer    监控项id。
  alarm_data_list.[N].collector_id
    integer    采集器id。
  alarm_data_list.[N].collector_name
    string    采集器名称。
  alarm_data_list.[N].alarm_rule_name
    string    告警规则名称。
  alarm_data_list.[N].alarm_rule_expression
    string    告警表达式。
  alarm_data_list.[N].alarm_first_time
    string    开始报警时间。
  alarm_data_list.[N].alarm_last_time
    string    最后一次报警时间。
  alarm_data_list.[N].alarm_level
    string    告警级别。
  alarm_data_list.[N].restrain_key
    string    唯一告警标识符。
  alarm_data_list.[N].status
    string    告警状态。
  total_count
    integer    消息总数。
```

## 输出示例

### 成功响应示例（HTTP 200）

```json
{
  "alarm_data_list": [
    {
      "alarm_content": "CPU0.025使用率为0.025",
      "alarm_data_type": "SINGLE",
      "alarm_first_time": "2022-10-23 18:12:53",
      "alarm_last_time": "2022-10-25 16:05:55",
      "alarm_level": "COMMON",
      "alarm_rule_expression": "(cpuRatio\u003e0)",
      "alarm_rule_id": 3,
      "alarm_rule_name": "alarm",
      "alarm_rule_type": "TEMPLATE",
      "app_name": "app_new3",
      "business_id": 1,
      "business_name": "default",
      "collector_id": 28,
      "collector_name": "JVM监控",
      "env_id": 7,
      "gmt_create": null,
      "gmt_modify": null,
      "id": 42,
      "instance_id": 8,
      "instance_name": "ins11_3",
      "ip_address": "192.168.0.87",
      "monitor_item_id": 46,
      "process_unit": "suzhou-roma-2-process-unit",
      "region": "suzhou-roma-2",
      "region_alarm_event_id": 122,
      "restrain_key": "7:8:3:TEMPLATE",
      "status": "ALERT",
      "template_id": 2,
      "version_number": null
    },
    {
      "alarm_content": "CPU0.025使用率为0.025",
      "alarm_data_type": "SINGLE",
      "alarm_first_time": "2022-10-23 18:02:44",
      "alarm_last_time": "2022-10-25 16:05:46",
      "alarm_level": "COMMON",
      "alarm_rule_expression": "(cpuRatio\u003e0)",
      "alarm_rule_id": 3,
      "alarm_rule_name": "alarm",
      "alarm_rule_type": "TEMPLATE",
      "app_name": "app_new5",
      "business_id": 1,
      "business_name": "default",
      "collector_id": 28,
      "collector_name": "JVM监控",
      "env_id": 5,
      "gmt_create": null,
      "gmt_modify": null,
      "id": 41,
      "instance_id": 4,
      "instance_name": "ins10_5",
      "ip_address": "192.168.0.87",
      "monitor_item_id": 28,
      "process_unit": "suzhou-roma-2-process-unit",
      "region": "suzhou-roma-2",
      "region_alarm_event_id": 121,
      "restrain_key": "5:4:3:TEMPLATE",
      "status": "ALERT",
      "template_id": 2,
      "version_number": null
    }
  ],
  "total_count": 2
}
```

## 常见错误码

该云服务完整的错误码表见 [errors.md](errors.md)。
