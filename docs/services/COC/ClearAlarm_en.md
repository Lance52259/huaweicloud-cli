# ClearAlarm

Batch Clear Alarm.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/alarm-mgmt/alarms/cancel`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --alarm_ids
    required    string    body    alarm ids
  --fault_recovery_time
    optional    integer    body    fault recovery time
  --is_service_interrupt
    optional    boolean    body    service interrupt
  --remarks
    optional    string    body    remarks
  --start_time
    optional    integer    body    start time
```

## Examples

1. Run `hcloud COC ClearAlarm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ClearAlarm --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "alarm_ids": "value",
    "fault_recovery_time": 1,
    "is_service_interrupt": true,
    "remarks": "value",
    "start_time": 1
  }
}
```

```bash
hcloud COC ClearAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  data.[N]
    array<string>    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
