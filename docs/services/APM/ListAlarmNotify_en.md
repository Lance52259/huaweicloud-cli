# ListAlarmNotify

Query the trigger details and history of an alarm.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/openapi/alarm/data/get-alarm-notify-list`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud APM ListAlarmNotify --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud APM ListAlarmNotify --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
