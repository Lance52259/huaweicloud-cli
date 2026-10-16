# InitializeTenant

Activates a tenant service.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/tenant/action/active`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_status
    required    string    body    Service status.
    - **active**: activated
    - **inactive**: inactive
```

## Examples

```bash
hcloud WorkspaceApp InitializeTenant --cli-profile=profileName --project_id=value --service_status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Tenant ID (**tenant_id**).
  service_status
    string    Indicates whether an enterprise is activated. The options are **active** and **inactive**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "project_id": "165454xx5845",
  "service_status": "active"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
