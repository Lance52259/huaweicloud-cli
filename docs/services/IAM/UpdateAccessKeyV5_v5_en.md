# UpdateAccessKeyV5

This API is used to modify a specified permanent access key of an IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `PUT /v5/users/{{user_id}}/access-keys/{{access_key_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --access_key_id
    required    string    path    Permanent access key ID (AK).
  --user_id
    required    string    path    IAM user ID.
  --status
    required    string    body    Status of the access key. The value can be active or inactive.
```

## Examples

```bash
hcloud IAM UpdateAccessKeyV5/v5 --cli-profile=profileName --access_key_id=value --user_id=value --status=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  access_key.user_id
    string    IAM user ID.
  access_key.access_key_id
    string    Permanent access key ID (AK).
  access_key.created_at
    string    Time when the access key was created.
  access_key.status
    string    Status of the access key. The value can be active or inactive.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_key": {
    "access_key_id": "access",
    "created_at": "2023-09-13T06:51:20.550Z",
    "status": "active",
    "user_id": "user"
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
