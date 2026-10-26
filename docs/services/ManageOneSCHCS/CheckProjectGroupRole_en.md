# CheckProjectGroupRole

This API is used to query whether a user group in a project has permissions.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `HEAD /v3/projects/{{project_id}}/groups/{{group_id}}/roles/{{role_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    User group ID
  --role_id
    required    string    path    Role ID
```

## Examples

```bash
hcloud ManageOneSCHCS CheckProjectGroupRole --cli-profile=profileName --project_id=value --group_id=value --role_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

No built-in error code data for this service.
