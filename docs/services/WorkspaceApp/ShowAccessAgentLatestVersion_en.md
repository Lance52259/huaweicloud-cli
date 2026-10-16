# ShowAccessAgentLatestVersion

Queries the latest HDA version of a tenant.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers/access-agent/latest-version`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud WorkspaceApp ShowAccessAgentLatestVersion --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  latest_version
    string    Latest HDA version of the tenant.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "latest_version": "20.1.4"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
