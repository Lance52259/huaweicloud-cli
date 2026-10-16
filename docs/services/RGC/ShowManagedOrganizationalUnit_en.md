# ShowManagedOrganizationalUnit

This API is used to query information about OUs registered with RGC.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-organizational-units/{{managed_organizational_unit_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --managed_organizational_unit_id
    required    string    path    ID of a registered OU.
```

## Examples

```bash
hcloud RGC ShowManagedOrganizationalUnit --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "created_at": "2023-11-21T06:51:08.882Z",
  "manage_account_id": "string",
  "organizational_unit_id": "string",
  "organizational_unit_name": "string",
  "organizational_unit_status": "string",
  "organizational_unit_type": "CORE",
  "parent_organizational_unit_id": "string",
  "parent_organizational_unit_name": "string",
  "updated_at": "2023-11-21T06:51:08.882Z"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
