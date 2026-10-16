# ShowFlinkMetric

This API is used to query monitoring information about Flink jobs. Monitoring information about multiple Flink jobs can be queried at the same time.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1.0/{{project_id}}/streaming/jobs/metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_ids.[N]
    required    array<integer>    body    List of job IDs.
```

## Examples

1. Run `hcloud DLI ShowFlinkMetric --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI ShowFlinkMetric --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "job_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI ShowFlinkMetric --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": true,
  "message": "Messages",
  "metrics": {
    "jobs": [
      {
        "job_id": 0,
        "metrics": {
          "sinks": [
            {
              "corrupted_records": 0,
              "name": "Source: KafKa_6070_KAFKA_SOURCE",
              "records": 0
            }
          ],
          "sources": [
            {
              "corrupted_records": 0,
              "name": "Source: KafKa_6070_KAFKA_SOURCE",
              "records": 0
            }
          ],
          "total_read_rate": 100,
          "total_write_rate": 100
        }
      }
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.16001",
  "error_msg": "The job ID does not exist. Provide an available job ID, which can be obtained from the DLI job list."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
