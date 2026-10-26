# DeleteServerGroups

Deletes a server group.
- > Before deleting a server group, delete all the servers in it. If this operation repeats, a successful message returned.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/app-server-groups/{{server_group_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --server_group_id
    required    string    path    Unique ID of a server group.
```

## Examples

```bash
hcloud WorkspaceApp DeleteServerGroups --cli-profile=profileName --project_id=value --server_group_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
