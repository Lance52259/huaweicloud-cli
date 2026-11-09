# CreateLoginProfileV5

This API is used to create the login information of a specified IAM user.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/users/{{user_id}}/login-profile`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    IAM user ID.
  --password
    required    string    body    IAM user password.
  --password_reset_required
    required    boolean    body    Indicates whether an IAM user needs to change their password upon the next login.
```

## Examples

```bash
hcloud IAM CreateLoginProfileV5/v5 --cli-profile=profileName --user_id=value --password=value --password_reset_required=true
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  login_profile.user_id
    string    IAM user ID.
  login_profile.password_reset_required
    boolean    Indicates whether an IAM user needs to change their password upon the next login.
  login_profile.password_expires_at
    string    Time when the password of an IAM user expires.
  login_profile.created_at
    string    Time when the IAM user login information was created.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "login_profile": {
    "created_at": "2023-09-13T08:03:10.781Z",
    "password_expires_at": "2023-09-13T08:03:10.781Z",
    "password_reset_required": true,
    "user_id": "user"
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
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
