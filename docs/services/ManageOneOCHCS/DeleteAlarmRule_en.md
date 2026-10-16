# DeleteAlarmRule

Delete an alarm rule.

call the sample for curl:
```
curl -v -H "Content-Type:application/json" -X DELETE "https://ip:port/v1.0/{projectId}/alarms/{alarm_id}"
```
**Interface SLA:**

|SLA|Definition|
|-----|-----|
|Request success rate| ≥ 99.9%|
|Availability|Tier 1|
|Data consistency|Eventual consistency can be achieved. The duration of inconsistency is less than 1 minute.|
|Throughput|60 times/minute|
|TP50 request latency|3000 ms|
|TP99.9 request latency|5000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `DELETE /V1.0/{{project_id}}/alarms/{{alarm_id}}`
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
hcloud ManageOneOCHCS DeleteAlarmRule --cli-profile=profileName --project_id=value --alarm_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
