# ListCollectorChannelGroup

This API is used to query the list of collection channel groups.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/groups`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --name
    optional    string    query    Name.
```

## Examples

```bash
hcloud SecMaster ListCollectorChannelGroup/v1 --cli-profile=profileName --project_id=value --workspace_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  [N].group_id
    string    UUID
  [N].name
    string    Tenant name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "group_id": "72ce1e35-af50-4bfc-8761-7781b75431ae",
    "name": "111"
  },
  {
    "group_id": "cfbb9194-8cd9-484e-8142-d68d221396f4",
    "name": "test"
  },
  {
    "group_id": "0c56f1bd-68fd-4d1f-b2f4-310b72b12dcd",
    "name": "POC"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
