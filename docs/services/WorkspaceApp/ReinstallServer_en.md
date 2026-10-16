# ReinstallServer

Reinstalls a server.
> - When a server goes abnormal and cannot be restored, or goes down after running for a while, the server can be reinstalled with the original image. Note: The reinstallation will reset the system disk.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-servers/{{server_id}}/actions/reinstall`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
  --update_access_agent
    optional    boolean    body    Whether to automatically upgrade the hda version.
```

## Examples

```bash
hcloud WorkspaceApp ReinstallServer --cli-profile=profileName --project_id=value --server_id=value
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
