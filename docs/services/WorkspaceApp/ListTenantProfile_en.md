# ListTenantProfile

Queries tenant information.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/tenant/profile`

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
hcloud WorkspaceApp ListTenantProfile --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  project_id
    string    Tenant ID (**tenant_id**).
  project_name
    string    Tenant name.
  tenant_domain_id
    string    Domain ID of the tenant.
  service_status
    string    Service status.
    - **active**: activated
    - **inactive**: inactive
  open_with_ad
    boolean    Whether to interconnect with the AD. If an AD is available, a message is displayed, indicating that both the single-session mode and multi-session mode are supported. If no AD is available, a message is displayed, indicating that only the VDI single-session mode is supported.
  tenant_domain_name
    string    Domain name of the tenant.
  create_time
    string    Time when the tenant information is created.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_time": "2016-03-28T00:00:00Z",
  "open_with_ad": true,
  "project_id": "165454xx5845",
  "project_name": "165454xx5845",
  "service_status": "active",
  "tenant_domain_id": "165454xx5845",
  "tenant_domain_name": "165454xx5845"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
