# ShowControlsForOrganizationalUnit

This API is used to query details about a governance policy enabled for a registered OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/controls/{{control_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  control.manage_account_id
    string    Management account ID.
  control.control_identifier
    string    Governance policy ID.
  control.name
    string    Name of a governance policy.
  control.description
    string    Description of a governance policy.
  control.control_objective
    string    Pre-defined objective that the governance policy helps you enforce.
  control.behavior
    string    Type of a governance policy. A governance policy can be preventive, detective, or proactive.
  control.owner
    string    Source of a governance policy.
  control.regional_preference
    string    Region options. It can be regional or global.
  regions.[N].region
    string    Region name.
  regions.[N].region_configuration_status
    string    Region status.
  state
    string    Status.
  message
    string    Status description.
  version
    string    Version of the current governance policy.
```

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
