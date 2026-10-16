# UpdateServer

Modifies a server.
> - The servers in the maintenance status are unavailable for new user accesses.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `PATCH /v1/{{project_id}}/app-servers/{{server_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_id
    required    string    path    Unique ID of a server.
  --description
    optional    string    body    Server description.
  --maintain_status
    optional    boolean    body    Server maintenance status identifier. Options:
    **true**: Add a tag.
    **false**: Remove a tag.
  --name
    optional    string    body    Server name. Requirements:
    1. Contains letters, digits, underscores (_), and hyphens (-).
    2. Contains 1 to 64 characters.
```

## Examples

1. Run `hcloud WorkspaceApp UpdateServer --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp UpdateServer --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "maintain_status": true,
    "name": "value"
  },
  "path": {
    "project_id": "value",
    "server_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp UpdateServer --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
