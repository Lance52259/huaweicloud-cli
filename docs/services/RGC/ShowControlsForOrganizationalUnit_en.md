# ShowControlsForOrganizationalUnit

This API is used to query details about a governance policy enabled for a registered OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/controls/{{control_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --control_id
    required    string    path    Governance policy ID.
  --managed_organizational_unit_id
    required    string    path    ID of a registered OU.
```

## Examples

```bash
hcloud RGC ShowControlsForOrganizationalUnit --cli-profile=profileName --control_id=value --managed_organizational_unit_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control": {
    "behavior": "string",
    "control_identifier": "string",
    "control_objective": "string",
    "description": "string",
    "manage_account_id": "string",
    "name": "string",
    "owner": "string",
    "regional_preference": "string"
  },
  "message": "string",
  "regions": [
    {
      "region": "string",
      "region_configuration_status": "string"
    }
  ],
  "state": "string",
  "version": "string"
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
