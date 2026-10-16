# ImportJob

Importing a Job

- Service: DLF (DLF)
- API Version: v1
- Request: `POST /v1/{{project_id}}/jobs/import`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --executeUser
    optional    string    body    -
  --jobsParam
    optional    object    body    Parameters of a specified job
  --params
    optional    object    body    Parameters of a public job
  --path
    optional    string    body    -
  --sameNamePolicy
    optional    string    body    -
```

## Examples

1. Run `hcloud DLF ImportJob --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DLF ImportJob --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "executeUser": "value",
    "jobsParam": "value",
    "params": "value",
    "path": "value",
    "sameNamePolicy": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud DLF ImportJob --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  taskId
    string    Job ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
