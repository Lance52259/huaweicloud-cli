# BatchDeleteServer

Deletes servers in batches.
> - [Only pay-per-use servers can be deleted. Delete yearly/monthly servers on the console. Servers are automatically deleted after unsubscription.](tag:HW) [Deletes servers in batches.](tag:HCS)

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/actions/batch-delete`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --items.[N]
    required    array<string>    body    Unique ID.
```

## Examples

1. Run `hcloud WorkspaceApp BatchDeleteServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchDeleteServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "items": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchDeleteServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    Job ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "575945548515770368"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
