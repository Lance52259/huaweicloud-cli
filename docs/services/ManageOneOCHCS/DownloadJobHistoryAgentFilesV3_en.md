# DownloadJobHistoryAgentFilesV3

Downloading the Result File of the agent.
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
- Request: `GET /rest/moautoops/v3/job-histories/{{jobHistoryId}}/agents/{{agentId}}/files`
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
hcloud ManageOneOCHCS DownloadJobHistoryAgentFilesV3 --cli-profile=profileName --agentId=value --jobHistoryId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

No built-in error code data for this service.
