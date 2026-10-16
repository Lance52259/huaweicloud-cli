# ListControlsForOrganizationalUnit

This API is used to list all governance policies enabled for a registered OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/controls`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --managed_organizational_unit_id
    required    string    path    ID of a registered OU.
  --limit
    optional    integer    query    Maximum number of pages that can be displayed on at once.
  --marker
    optional    string    query    Page marker.
```

## Examples

```bash
hcloud RGC ListControlsForOrganizationalUnit --cli-profile=profileName --managed_organizational_unit_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control_summaries": [
    {
      "behavior": "string",
      "control_identifier": "string",
      "control_objective": "string",
      "description": "string",
      "guidance": "string",
      "implementation": "string",
      "manage_account_id": "string",
      "name": "string",
      "owner": "string",
      "regional_preference": "string",
      "service": "string",
      "state": "string",
      "version": "string"
    }
  ],
  "page_info": {
    "current_count": 0,
    "next_marker": "string"
  }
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
