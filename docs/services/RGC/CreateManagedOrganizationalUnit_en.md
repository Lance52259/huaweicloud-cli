# CreateManagedOrganizationalUnit

This API is used to create an OU in an organization via RGC. The OU will be automatically registered in RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/managed-organization/managed-organizational-units`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --name
    required    string    body    Name of the new OU.
  --parent_id
    required    string    body    Unique ID of the root OU or OU you want to create a new OU in.
```

## Examples

```bash
hcloud RGC CreateManagedOrganizationalUnit --cli-profile=profileName --name=value --parent_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "created_at": "2023-11-21T06:51:45.364Z",
  "manage_account_id": "string",
  "organizational_unit_id": "string",
  "organizational_unit_name": "string",
  "organizational_unit_status": "string",
  "organizational_unit_type": "CORE",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
