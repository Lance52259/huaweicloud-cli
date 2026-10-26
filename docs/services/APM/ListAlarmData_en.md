# ListAlarmData

This API is used to query the alarm list.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/alarm/data/get-alarm-data-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID.
  --business_id
    required    integer    body    Application ID.
  --region
    required    string    body    Region name.
  --alarm_end_time
    optional    string    body    Alarm end time.
  --alarm_level
    optional    string    body    Alarm severity. Options: COMMON and CRITICAL.
  --alarm_start_time
    optional    string    body    Alarm start time.
  --app_name
    optional    string    body    Component environment name.
  --collector_id
    optional    integer    body    Collector ID.
  --env_list.[N]
    optional    array<integer>    body    Environment set.
  --ip_address
    optional    string    body    IP address of the instance.
  --keyword
    optional    string    body    Keyword.
  --monitor_item_id
    optional    integer    body    Monitoring item ID.
  --page
    optional    integer    body    Page number.
  --page_size
    optional    integer    body    Number of records on each page.
  --status
    optional    string    body    Alarm status. Options: RECOVER, ABNORMAL, and ALERT.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ListAlarmData --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListAlarmData --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ListAlarmData --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_data_list": [
    {
      "alarm_content": "The CPU usage is 0.025.",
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
      "collector_name": "JVM Monitoring",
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
      "alarm_content": "The CPU usage is 0.025.",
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
      "collector_name": "JVM Monitoring",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
