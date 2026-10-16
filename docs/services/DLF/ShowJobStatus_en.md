# ShowJobStatus

Querying the Running Status of a Real-Time Job

- Service: DLF (DLF)
- API Version: v1
- Request: `GET /v1/{{project_id}}/jobs/{{job_name}}/status`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --job_name
    required    string    path    Job name
```

## Examples

```bash
hcloud DLF ShowJobStatus --cli-profile=profileName --project_id=value --job_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    -
  status
    string    -
  starttime
    string    -
  endTime
    string    -
  lastUpdateTime
    string    Last update time
  nodes.[N].name
    string    -
  nodes.[N].status
    string    -
  nodes.[N].logPath
    string    -
  nodes.[N].nodeType
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
