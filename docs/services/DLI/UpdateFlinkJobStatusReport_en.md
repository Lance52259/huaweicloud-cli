# UpdateFlinkJobStatusReport

This API is used to process the reported information about the Flink job status on the edge.

- Service: DLI (DLI)
- API Version: v1
- Request: `POST /v1/{{project_id}}/edgesrv/job-report`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --jobs.[N].create_time
    required    integer    body    Timestamp.
  --jobs.[N].status
    required    string    body    Job status.
  --message_id
    required    string    body    Message ID.
  --jobs.[N].exceptions
    optional    string    body    Job exception information.
  --jobs.[N].job_id
    optional    integer    body    Job ID.
  --jobs.[N].metrics
    optional    string    body    Job metric information.
  --jobs.[N].plan
    optional    string    body    Job execution plan.
  --msg_confirm_topic
    optional    string    body    Topic for confirming messages.
```

## Examples

1. Run `hcloud DLI UpdateFlinkJobStatusReport --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLI UpdateFlinkJobStatusReport --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "jobs": [
      {
        "create_time": 1,
        "exceptions": "value",
        "job_id": 1,
        "metrics": "value",
        "plan": "value",
        "status": "value"
      }
    ],
    "message_id": "value",
    "msg_confirm_topic": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLI UpdateFlinkJobStatusReport --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "is_success": "true",
  "message": "The IEF Flink job status is reported."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DLI.28206",
  "error_msg": "Failed to report the IEF Flink job status."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
