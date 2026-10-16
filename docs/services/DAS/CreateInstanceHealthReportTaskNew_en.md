# CreateInstanceHealthReportTaskNew

Create instance health report task

- Service: DAS (DAS)
- API Version: v3
- Request: `POST /v3/{{project_id}}/health-report/{{instance_id}}/create-instance-health-report-task`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance_id
    required    string    path    Instance ID
  --end_at
    required    integer    body    End time (Unix timestamp, in milliseconds)
  --start_at
    required    integer    body    Start time (Unix timestamp, in milliseconds)
```

## Examples

```bash
hcloud DAS CreateInstanceHealthReportTaskNew --cli-profile=profileName --project_id=value --instance_id=value --end_at=1 --start_at=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_success
    boolean    Whether successful
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_success": true
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
