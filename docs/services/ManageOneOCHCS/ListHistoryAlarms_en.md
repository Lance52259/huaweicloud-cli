# ListHistoryAlarms

This API is used to obtain historical alarms.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/alarm-histories"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/alarm-histories`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    optional    string    query    Indicates the alarm rule ID.
  --alarm_name
    optional    string    query    Alarm rule name.
  --alarm_status
    optional    string    query    Alarm rule status.
  --from
    optional    integer    query    Indicates the start time for querying data. The value is a UNIX timestamp in ms.
  --group_id
    optional    string    query    ID of the group where the current resource resides.
  --limit
    optional    integer    query    Indicates the number of data records on each page..
  --namespace
    optional    string    query    Indicates the namespace.
  --start
    optional    integer    query    Indicates the start number of pagination query
  --to
    optional    integer    query    Indicates the end time for querying data. The value is a UNIX timestamp in ms. The start time must be earlier than the end time.
```

## Examples

1. Run `hcloud ManageOneOCHCS ListHistoryAlarms --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneOCHCS ListHistoryAlarms --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "alarm_id": "value",
    "alarm_name": "value",
    "alarm_status": "value",
    "from": 1,
    "group_id": "value",
    "limit": 1,
    "namespace": "value",
    "start": 1,
    "to": 1
  }
}
```

```bash
hcloud ManageOneOCHCS ListHistoryAlarms --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "alarm_histories": [
    {
      "alarm_action_enabled": true,
      "alarm_actions": [
        {
          "notificationList": [],
          "type": "notification"
        }
      ],
      "alarm_description": "",
      "alarm_enabled": true,
      "alarm_id": "al1450321795427dR8p5mQBo",
      "alarm_name": "alarm-rp0f",
      "alarm_status": "alarm",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 1,
        "filter": "average",
        "period": 300,
        "unit": "B/s",
        "value": 6
      },
      "datapoints": [
        {
          "time": 1450234800000,
          "value": 0.52
        }
      ],
      "insufficientdata_actions": [
        {
          "notificationList": [],
          "type": "notification"
        }
      ],
      "metric": {
        "dimensions": [
          {
            "name": "instance_id",
            "value": "33328f02-3814-422e-b688-bfdba93d4051"
          }
        ],
        "metric_name": "network_outgoing_bytes_rate_inband",
        "namespace": "SYS.ECS"
      },
      "ok_actions": [
        {
          "notificationList": [],
          "type": "notification"
        }
      ],
      "trigger_time": 1450321796817
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
