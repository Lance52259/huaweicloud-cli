# ShowAnalysisSessionStatus

Query session analysis status

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/session-analysis-status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --node_id
    required    string    path    Node ID
  --job_id
    required    string    query    Job ID
```

## Examples

```bash
hcloud DAS ShowAnalysisSessionStatus --cli-profile=profileName --project_id=value --instance_id=value --node_id=value --job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    Task status: pending/running/finished/error/timeout
  error_msg
    string    Error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_msg": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
