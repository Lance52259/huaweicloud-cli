# SendUserEmailVerifyCode

This API is used to send an email verification code.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `POST /v4/user/email-verify-code`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --email
    optional    string    body    **Definition**
    Email address.
    **Range**
    1–1,000 characters.
  --verify_code
    optional    string    body    **Definition**
    Verification code.
    **Range**
    1–1,000 characters.
```

## Examples

```bash
hcloud CodeArtsRepo SendUserEmailVerifyCode/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  result
    string    **Definition**
    Result of sending an email verification code.
    **Range**
    1–1,000 characters.
```

## Output Examples

### Successful response example (HTTP 201)

```json
{
  "result": "Verification Code Sent"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "Authentication information expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
