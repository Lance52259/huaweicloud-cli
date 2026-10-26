# DeleteAlarm

This API is used to delete an alarm rule.
For API V1, only an alarm rule can be configured for a single resource. You are advised to use the API for [Deleting Alarm Rules in Batches](BatchDeleteAlarmRules.xml).

- Service: CES (CES)
- API Version: v1
- Request: `DELETE /V1.0/{{project_id}}/alarms/{{alarm_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --alarm_id
    required    string    path    **Definition**:
    Alarm rule ID.
    **Constraints**:
    N/A
    **Range**:
    The value starts with **al** and is followed by 22 characters of letters, digits, or a combination of both. It contains 24 characters.
    **Default Value**:
    N/A
```

## Examples

```bash
hcloud CES DeleteAlarm/v1 --cli-profile=profileName --project_id=value --alarm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
