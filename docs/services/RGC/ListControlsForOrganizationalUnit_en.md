# ListControlsForOrganizationalUnit

This API is used to list all governance policies enabled for a registered OU in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/managed-organizational-units/{{managed_organizational_unit_id}}/controls`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

## Output

Successful response (HTTP 200) fields:

```text
  control_summaries.[N].manage_account_id
    string    Management account ID.
  control_summaries.[N].control_identifier
    string    Governance policy ID.
  control_summaries.[N].state
    string    Controls if governance policies are enabled.
  control_summaries.[N].version
    string    Version of the current governance policy.
  control_summaries.[N].name
    string    Name of a governance policy.
  control_summaries.[N].description
    string    Description of a governance policy.
  control_summaries.[N].control_objective
    string    Pre-defined objective that the governance policy helps you enforce.
  control_summaries.[N].behavior
    string    Type of a governance policy. A governance policy can be preventive, detective, or proactive.
  control_summaries.[N].owner
    string    Source of a governance policy.
  control_summaries.[N].regional_preference
    string    Region options. It can be regional or global.
  control_summaries.[N].guidance
    string    Necessity of a governance policy.
  control_summaries.[N].service
    string    Service the governance policy applies to.
  control_summaries.[N].implementation
    string    Policy type.
  page_info
    string    Number of records displayed on the current page.
  page_info.next_marker
    string    Used in the marker request parameter to get the next part of the output. Repeat this operation until the response element comes back as null. If present, more output is available than that included in the current response.
  page_info.current_count
    integer    Number of records displayed on the current page.
```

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
