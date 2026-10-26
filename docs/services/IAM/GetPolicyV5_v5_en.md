# GetPolicyV5

This API is used to obtain an identity policy based on the identity policy ID.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/policies/{{policy_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Language of the returned message. The value can be **zh-cn** or **en-us** and is **zh-cn** by default.
  --policy_id
    required    string    path    Identity policy ID. The value contains 1 to 64 characters, including only letters, digits, and hyphens (-).
```

## Examples

```bash
hcloud IAM GetPolicyV5/v5 --cli-profile=profileName --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "policy": {
    "attachment_count": 0,
    "created_at": "2023-09-25T07:49:11.582Z",
    "default_version_id": "v1",
    "description": "description",
    "path": "",
    "policy_id": "string",
    "policy_name": "name",
    "policy_type": "custom",
    "updated_at": "2023-09-25T07:49:11.582Z",
    "urn": "iam::accountid:policy:name"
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
