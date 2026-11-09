# ListDriftDetails

This API is used to list all drift details of the landing zone.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/governance/drift-details`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ListDriftDetails --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  drift_details.[N].managed_account_id
    string    Management account ID.
  drift_details.[N].drift_type
    string    Drift type.
  drift_details.[N].drift_target_id
    string    ID of an enrolled account or registered OU where drift occurs.
  drift_details.[N].drift_target_type
    string    Type of the entity in the drift state. It can be accounts, OUs, or policies.
  drift_details.[N].drift_message
    string    Drift.
  drift_details.[N].parent_organizational_unit_id
    string    ID of a registered parent OU.
  drift_details.[N].solve_solution
    string    Method for repairing drift.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "drift_details": [
    {
      "drift_message": "string",
      "drift_target_id": "string",
      "drift_target_type": "string",
      "drift_type": "string",
      "managed_account_id": "string",
      "parent_organizational_unit_id": "string",
      "solve_solution": "string"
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
