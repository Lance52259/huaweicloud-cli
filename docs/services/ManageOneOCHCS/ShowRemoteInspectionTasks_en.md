# ShowRemoteInspectionTasks

Querying Information About a Remote Health Check Task

  |SLA Item|Definition|
  |-----|-----|
  |Request Success Rate|≥99%|
  |Availability|Tier 1|
  |Data Consistency|Eventually consistent, inconsistent duration < 1min|
  |Throughput|500 times/minute|
  |TP50 Request Delay|500 ms|
  |TP99.9 Request Delay|1000 ms|


- Service: ManageOneOCHCS (ManageOneOCHCS)
- API Version: v1
- Request: `GET /oc/fusioncare/v1/tasks`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --item_id
    required    string    query    Check item ID. Its value is obtained from the items field contained in the request of the API "Creating a Remote Health Check Task" in "System Maintenance."
  --task_id
    required    string    query    Task ID. Its value is obtained from the data field contained in the response of the API "Creating a Remote Health Check Task" in "System Maintenance."
```

## Examples

```bash
hcloud ManageOneOCHCS ShowRemoteInspectionTasks --cli-profile=profileName --item_id=value --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "resultList": [
    {
      "data": "{\"1103\":\"00000005\"}",
      "message": "inspect task is running, agent not report data. agent taskId is 1234",
      "resultCode": "00000005"
    },
    {
      "data": "{\"1104\":\"00000007\"}",
      "message": "the execute task is not exist. subtask is not exist",
      "resultCode": "00000007"
    }
  ]
}
```

## Common Error Codes

No built-in error code data for this service.
