# DeleteAutoOpsJob

Delete a Job.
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
- Request: `DELETE /rest/moautoops/v1/jobs/{{jobId}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --jobId
    required    string    path    Indicates the job ID.Jobs can be deleted in batches. Job IDs are separated by commas (,). A maximum of 100 jobs can be deleted.
```

## Examples

```bash
hcloud ManageOneOCHCS DeleteAutoOpsJob --cli-profile=profileName --jobId=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "name": []
}
```

## Common Error Codes

No built-in error code data for this service.
