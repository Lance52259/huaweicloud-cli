# ShowJob

Viewing job details.
|SLA Item|Definition|
|-----|-----|
|Request Success Rate| ≥99.9%|
|Availability|Tier 1|
|Data Consistency|Whether data is consistent (the inconsistency duration is shorter than 1 minute).|
|Throughput|60 times/minute|
|TP50 request delay|500 ms|
|TP99.9 request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /rest/moautoops/v1/jobs/{{jobId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --jobId
    required    string    path    Indicates the job ID.The maximum length is 64 characters.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowJob --cli-profile=profileName --jobId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "executeMode": "repeat",
  "frequency": "day",
  "fretime": 1,
  "id": "MO_ID_ALERM",
  "inputParams": [],
  "jobType": "operation",
  "lastExecuteStatus": "failed",
  "lastExecuteTime": "1585133839361",
  "name": "test",
  "operationId": "check_resources_managed",
  "operationName": "test",
  "sameParams": true,
  "startTime": 1585047439275,
  "startingStatus": "on",
  "targets": [
    {
      "id": "local",
      "ip": null,
      "name": null,
      "runningStatus": null,
      "type": null
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
