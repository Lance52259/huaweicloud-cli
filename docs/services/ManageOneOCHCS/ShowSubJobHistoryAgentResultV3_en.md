# ShowSubJobHistoryAgentResultV3

Viewing the agent execution result of a sub historical job.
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
- Request: `GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/agents/{{agentId}}/result`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --agentId
    required    string    path    Indicates the device agent ID.
  --jobHistoryId
    required    string    path    Indicates the historical job ID.Digits,The maximum length is 19.
```

## Examples

```bash
hcloud ManageOneOCHCS ShowSubJobHistoryAgentResultV3 --cli-profile=profileName --agentId=value --jobHistoryId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "agentId": "c8b07c71-0b9c-320a-9a2e-8d56631a17b6",
  "deviceName": "ManageOne-SMP01",
  "endTime": 1704197643200,
  "id": "1F661798DB8934DD98EFBDBD63000B25",
  "message": "completed",
  "outputFiles": [
    {
      "name": "crontab_file",
      "store_name": "2024-11-04-11-09-39.160990200-DESKTOP-JBHATG6-10.182.126.233-crontab"
    },
    {
      "name": "log_file",
      "store_name": "2024-11-04-11-09-39.166213200-DESKTOP-JBHATG6-10.182.126.233-messages"
    }
  ],
  "result": {
    "arguments": {
      "fileCount": "111",
      "hostname": "ManageOne-SMP01"
    },
    "code": 127,
    "stdout": "hello, autoops"
  },
  "startTime": 1704197643000,
  "status": "",
  "success": true
}
```

## Common Error Codes

No built-in error code data for this service.
