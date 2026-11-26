# CreateAccessKeyV5

This API is used to create a permanent access key for an IAM user.

AKs or SKs are identity credentials for using development tools (API, CLI, and SDK) to access resources and cannot be used for console login. AK is a unique identifier used in conjunction with SK to sign requests cryptographically, ensuring that the requests are secret, complete, and correct.

- Service: IAM (IAM)
- API Version: v5
- Request: `POST /v5/users/{{user_id}}/access-keys`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --user_id
    required    string    path    IAM user ID.
  --description
    optional    string    body    Description of the access key.
```

## Examples

```bash
hcloud IAM CreateAccessKeyV5/v5 --cli-profile=profileName --user_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  access_key.user_id
    string    IAM user ID.
  access_key.access_key_id
    string    ID of the created permanent access key (AK).
  access_key.created_at
    string    Time when the access key was created.
  access_key.secret_access_key
    string    Created SK.
  access_key.status
    string    Status of the access key. The value can be active or inactive.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "access_key": {
    "access_key_id": "access",
    "created_at": "2023-09-13T06:51:20.550Z",
    "secret_access_key": "secret",
    "status": "active",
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
