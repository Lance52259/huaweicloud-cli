# ShowOneAlarmRule

Obtain a single alarm.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X GET "https://ip:port/v1.0/{projectId}/alarms/{alarm_id}"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /V1.0/{{project_id}}/alarms/{{alarm_id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    Indicates the alarm rule ID.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowOneAlarmRule --cli-profile=profileName --project_id=value --alarm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metric_alarms": [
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
      "alarm_level": 2,
      "alarm_name": "alarm-rp0f",
      "alarm_state": "alarm",
      "condition": {
        "comparison_operator": "\u003e=",
        "count": 1,
        "filter": "average",
        "period": 300,
        "unit": "B/s",
        "value": 6
      },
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
      "update_time": 1450321796817
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
