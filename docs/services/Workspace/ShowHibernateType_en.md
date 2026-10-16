# ShowHibernateType

Queries the hibernation type.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/hibernate-type`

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
hcloud Workspace ShowHibernateType --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  tenant_id
    string    Tenant ID.
  hibernate_type
    string    ECS hibernation type.
    - **SUSPEND**: out-of-band cold hibernation
    - **PAUSE**: out-of-band hot hibernation
  shutdown_days
    integer    Hibernation duration (days).
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "hibernate_type": "PAUSE",
  "shutdown_days": 15,
  "tenant_id": "902b906e372241fe9b4e2e7280d64613"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
