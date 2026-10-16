# ShowNodes

get nodes by table

- Service: DataArtsStudio (DataArtsStudio)
- API Version: v1
- Request: `GET /v1/{{project_id}}/datamap/table/{{guid}}/node`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --instance
    required    string    header    Instance id
  --guid
    required    string    path    guid
```

## Examples

```bash
hcloud DataArtsStudio ShowNodes --cli-profile=profileName --project_id=value --instance=value --guid=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].task_id
    string    node id
  [N].job_name
    string    node name
  [N].workspace_id
    string    workspace id
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "job_name": "ETL_Job_dli2dws",
    "task_id": "937987",
    "workspace_id": "b88c445407b24283aa949f9833a38fd8"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
