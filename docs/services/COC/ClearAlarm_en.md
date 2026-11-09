# ClearAlarm

Batch Clear Alarm.

- Service: COC (COC)
- API Version: v1
- Request: `POST /v1/alarm-mgmt/alarms/cancel`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud COC ClearAlarm --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud COC ClearAlarm --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "alarm_ids": "string",
    "fault_recovery_time": 0,
    "is_service_interrupt": true,
    "remarks": "string",
    "start_time": 0
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud COC ClearAlarm --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
