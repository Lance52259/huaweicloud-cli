# DeleteAppIcon

Deletes a custom application icon and restores the default application icon. If the operation is performed repeatedly, a success response (HTTP status code 200) is returned.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/app-groups/{{app_group_id}}/apps/{{app_id}}/icon`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
  --app_id
    required    string    path    Application ID.
```

## Examples

```bash
hcloud WorkspaceApp DeleteAppIcon --cli-profile=profileName --project_id=value --app_group_id=value --app_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
