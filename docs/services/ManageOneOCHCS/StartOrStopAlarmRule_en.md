# StartOrStopAlarmRule

Enable or disable an alarm rule.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X PUT -d "{json}" "https://ip:port/v1.0/{projectId}/alarms/{alarm_id}/action"
```


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `PUT /V1.0/{{project_id}}/alarms/{{alarm_id}}/action`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    Indicates the alarm rule ID.
  --alarm_enabled
    required    boolean    body    Indicates whether to enable the alarm. Value true indicates the alarm is to be enabled. Value false indicates the alarm is to be disabled.
```

## Examples

```bash
hcloud ManageOneOCHCS StartOrStopAlarmRule --cli-profile=profileName --project_id=value --alarm_id=value --alarm_enabled=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
