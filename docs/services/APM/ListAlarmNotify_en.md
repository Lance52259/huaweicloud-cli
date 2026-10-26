# ListAlarmNotify

Query the trigger details and history of an alarm.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/alarm/data/get-alarm-notify-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --x-business-id
    required    integer    header    Application ID, which is used for authentication.
  --alarm_data_id
    required    integer    body    Alarm event ID.
  --region
    required    string    body    Region name.
  --page
    optional    integer    body    Page number.
  --page_size
    optional    integer    body    Number of records on each page.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud APM ListAlarmNotify --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListAlarmNotify --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud APM ListAlarmNotify --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "front_alarm_notify_results": [
    {
      "alarm_content": "The CPU usage is 0.017.",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 22:58:27",
      "id": 1741,
      "notify_status": false,
      "notify_type": "RECOVER",
      "template_id": 2
    },
    {
      "alarm_content": "The CPU usage is 0.017.",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 22:58:26",
      "id": 1735,
      "notify_status": false,
      "notify_type": "RECOVER",
      "template_id": 2
    },
    {
      "alarm_content": "The CPU usage is 0.017.",
      "alarm_data_event_id": 42,
      "alarm_rule_id": 3,
      "gmt_create": "2022-10-09 21:20:11",
      "id": 682,
      "notify_status": false,
      "notify_type": "RECOVER",
      "template_id": 2
    },
    {
      "alarm_content": "The CPU usage is 0.021.",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
