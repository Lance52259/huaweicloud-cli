# CheckPublishApp

Verifies the application to be published. Applications with the same name cannot be published.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups/{{app_group_id}}/apps/actions/check`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    path    Application group ID.
  --name
    required    string    body    Application name.
```

## Examples

```bash
hcloud WorkspaceApp CheckPublishApp --cli-profile=profileName --project_id=value --app_group_id=value --name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  result
    boolean    Check results.
  validate_rule
    string    Verification type.
    **naming**: naming rules
    **duplicate**
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": true,
  "validate_rule": "duplicate"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
