# CreateManagedOrganizationalUnit

This API is used to create an OU in an organization via RGC. The OU will be automatically registered in RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `POST /v1/managed-organization/managed-organizational-units`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 201) fields:

```text
  manage_account_id
    string    Management account ID.
  organizational_unit_id
    string    ID of a registered OU.
  organizational_unit_name
    string    Name of a registered OU.
  organizational_unit_status
    string    Status of a registered OU.
  organizational_unit_type
    string    Type of an OU. * CORE - Foundational OU * CUSTOM - OU * ROOT - Root OU
  parent_organizational_unit_id
    string    ID of a registered parent OU.
  parent_organizational_unit_name
    string    Name of a registered parent OU.
  created_at
    string    Time when a registered OU was created.
  landing_zone_version
    string    Landing zone version of a registered OU.
```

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
