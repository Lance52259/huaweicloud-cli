# ShowUserLastLoginV5

This API is used to query the last login time of an IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `GET /v5/users/{{user_id}}/last-login`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    IAM user ID.
```

## Examples

```bash
hcloud IAM ShowUserLastLoginV5/v5 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  user_last_login.last_login_at
    string    Last login time of an IAM user. If the value is **null**, the user has never logged in.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user_last_login": {
    "last_login_at": "2023-09-13T03:32:02.563Z"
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
