# StartAnalysisSession

Start session analysis

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/instances/{{instance_id}}/nodes/{{node_id}}/session-analysis`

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
  --collect_request_id
    required    string    body    Collect session request ID
```

## Examples

```bash
hcloud DAS StartAnalysisSession --cli-profile=profileName --project_id=value --instance_id=value --node_id=value --collect_request_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  job_id
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "job_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
