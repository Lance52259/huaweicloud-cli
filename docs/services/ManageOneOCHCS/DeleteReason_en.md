# DeleteReason

This interface is used to delete possible causes and troubleshooting suggestions of an alarm.

|SLA Item|Description |
|-----|-----|
|Request success rate|≥99%|
|Availability|Tier1|
|Data consistency|Eventually consistent, inconsistent duration < 1 minute|
|Throughput(tiny2)|5 tps|
|Throughput(small)|5 tps|
|Throughput(medium)|5 tps|
|Throughput(large)|5 tps|
|TP50 request delay|100 ms|
|TP99.9 request delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /rest/fault/v1/alarm-reasons/{{alarm-group-id}}/{{alarm-id}}/{{reason-id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --alarm-group-id
    required    string    path    Indicates the alarm group ID. If the value is unavailable, the source system type is used instead. (Note: If a device rather than a system is interconnected, this field indicates the ID of the device type.)
  --alarm-id
    required    string    path    Indicates the alarm ID. An alarm ID is unique in a driver.
  --reason-id
    required    string    path    Indicates the alarm cause ID. The value must be an integer string. If the value is not an integer string, it is converted to an integer string.
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteReason --cli-profile=profileName --alarm-group-id=value --alarm-id=value --reason-id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultCode": "success"
}
```

## Common Error Codes

No built-in error code data for this service.
