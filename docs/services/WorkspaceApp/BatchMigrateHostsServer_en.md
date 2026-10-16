# BatchMigrateHostsServer

Migrates the servers at the source cloud host to Workspace servers.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-servers/hosts/batch-migrate`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --host_id
    required    string    body    Specifies the ID of the target cloud office host.
  --server_ids.[N]
    required    array<string>    body    Application server ID set.
```

## Examples

1. Run `hcloud WorkspaceApp BatchMigrateHostsServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchMigrateHostsServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "host_id": "value",
    "server_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchMigrateHostsServer --cli-profile=profileName --cli-jsonInput=request.json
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
  "job_id": "575768277444198400"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
