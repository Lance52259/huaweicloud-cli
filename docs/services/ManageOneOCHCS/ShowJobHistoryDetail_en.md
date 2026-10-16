# ShowJobHistoryDetail

View details about a historical job.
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
- Request: `GET /rest/moautoops/v1/job-histories/{{jobHistoryId}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --jobHistoryId
    required    string    path    Indicates the historical job ID.Digits,The maximum length is 19.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowJobHistoryDetail --cli-profile=profileName --jobHistoryId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "costTime": 5616,
  "endTime": "1584171929285",
  "executeEnvironment": "agent",
  "executeMode": "manual",
  "executingCount": 0,
  "executor": "admin",
  "failCode": null,
  "failDetail": null,
  "failedCount": 1,
  "graphContent": null,
  "id": "4011",
  "inputParams": [
    {
      "datatype": null,
      "fileName": null,
      "hide": false,
      "mandatory": false,
      "paramDesc": null,
      "paramId": "6056",
      "paramName": "user",
      "paramSeq": 0,
      "paramType": "text",
      "paramValue": "dbuser",
      "paramValueExt": [],
      "validateRule": null
    }
  ],
  "jobId": null,
  "jobName": "shell",
  "jobStatus": "failed",
  "jobType": "operation",
  "name": "shell20200314154523",
  "operationId": "FFFF116056654CFEB2496AFEC21D1B28",
  "operationName": "shell",
  "outputParams": [],
  "remark": null,
  "scriptContent": "eeee",
  "scriptLanguage": "shell",
  "startTime": "1584171923669",
  "successCount": 0,
  "taskInfos": [],
  "waitingCount": 0
}
```

## Common Error Codes

No built-in error code data for this service.
