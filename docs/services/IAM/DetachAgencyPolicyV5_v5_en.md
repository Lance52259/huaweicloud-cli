# DetachAgencyPolicyV5

This API is used to detach a specified identity policy from a specified agency or trust agency.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/policies/{{policy_id}}/detach-agency`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Identity policy ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --agency_id
    required    string    body    Agency or trust agency ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
```

## Examples

```bash
hcloud IAM DetachAgencyPolicyV5/v5 --cli-profile=profileName --policy_id=value --agency_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Error response example (HTTP 403)

```json
{
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
