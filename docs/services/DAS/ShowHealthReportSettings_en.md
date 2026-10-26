# ShowHealthReportSettings

Querying Instance Diagnostic Report Settings

- Service: DAS (DAS)
- API Version: v3
- Request: `GET /v3/{{project_id}}/instances/{{instance_id}}/health-report/settings`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
```

## Examples

```bash
hcloud DAS ShowHealthReportSettings --cli-profile=profileName --project_id=value --instance_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  update_at
    integer    Update Time
  do_ai_anomaly_detection
    boolean    Whether to perform AI anomaly detection
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "do_ai_anomaly_detection": true,
  "update_at": 1738740294826
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
