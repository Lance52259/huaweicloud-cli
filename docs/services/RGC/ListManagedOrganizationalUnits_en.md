# ListManagedOrganizationalUnits

This API is used to list registered OUs that governance policies have been enabled for.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/managed-organization/managed-organizational-units`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --control_id
    optional    string    query    ID of a governance policy.
  --limit
    optional    integer    query    Maximum number of pages that can be displayed on at once.
  --marker
    optional    string    query    Page marker.
```

## Examples

```bash
hcloud RGC ListManagedOrganizationalUnits --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  managed_organizational_units.[N]
    array<string>    Information about a registered OU.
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
  "managed_organizational_units": [
    {
      "created_at": "string",
      "landing_zone_version": "string",
      "manage_account_id": "string",
      "message": "string",
      "organizational_unit_id": "string",
      "organizational_unit_name": "string",
      "organizational_unit_status": "string",
      "organizational_unit_type": "string",
      "parent_organizational_unit_id": "string",
      "parent_organizational_unit_name": "string",
      "updated_at": "string"
    }
  ],
  "page_info": {
    "current_count": 1,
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
