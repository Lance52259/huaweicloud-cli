# GetPolicyVersionV5

This API is used to query the version information, including the identity policy document of a specified identity policy.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/policies/{{policy_id}}/versions/{{version_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --policy_id
    required    string    path    Identity policy ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
  --version_id
    required    string    path    Identity policy version. The value is a character string starting with **v** and followed by digits, for example, **v5**.
```

## Examples

```bash
hcloud IAM GetPolicyVersionV5/v5 --cli-profile=profileName --policy_id=value --version_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy_version": {
    "created_at": "2023-09-25T08:00:51.537Z",
    "document": "{\"Version\":\"5.0\",\"Statement\":[{\"Effect\":\"Allow\",\"Action\":[\"*\"]}]}",
    "is_default": true,
    "version_id": "v1"
  }
}
```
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
