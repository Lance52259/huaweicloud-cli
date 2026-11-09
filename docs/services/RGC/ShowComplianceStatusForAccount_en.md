# ShowComplianceStatusForAccount

This API is used to query the compliance status of resources in an enrolled account in an organization.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/managed-accounts/{{managed_account_id}}/compliance-status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --managed_account_id
    required    string    path    ID of an enrolled account.
  --control_id
    optional    string    query    ID of a governance policy.
```

## Examples

```bash
hcloud RGC ShowComplianceStatusForAccount --cli-profile=profileName --managed_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  compliance_status
    string    Compliance status.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "compliance_status": "string"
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
