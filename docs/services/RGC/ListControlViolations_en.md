# ListControlViolations

This API is used to list all non-compliant resources in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/control-violations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --account_id
    optional    string    query    ID of an enrolled account.
  --organizational_unit_id
    optional    string    query    ID of a registered OU.
```

## Examples

```bash
hcloud RGC ListControlViolations --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  control_violations.[N].account_id
    string    ID of an enrolled account.
  control_violations.[N].account_name
    string    Name of an enrolled account.
  control_violations.[N].display_name
    string    Display name of a governance policy.
  control_violations.[N].name
    string    Name of a governance policy.
  control_violations.[N].control_id
    string    Governance policy ID.
  control_violations.[N].parent_organizational_unit_id
    string    ID of a registered parent OU.
  control_violations.[N].parent_organizational_unit_name
    string    Name of a registered parent OU.
  control_violations.[N].region
    string    Region name.
  control_violations.[N].resource
    string    Non-compliant resources of a governance policy.
  control_violations.[N].resource_name
    string    Name of a non-compliant resource.
  control_violations.[N].resource_type
    string    Type of non-compliant resources of a governance policy.
  control_violations.[N].service
    string    Cloud service name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "control_violations": [
    {
      "account_id": "string",
      "account_name": "string",
      "control_id": "string",
      "display_name": "string",
      "name": "string",
      "parent_organizational_unit_id": "string",
      "parent_organizational_unit_name": "string",
      "region": "string",
      "resource": "string",
      "resource_name": "string",
      "resource_type": "string",
      "service": "string"
    }
  ]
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
