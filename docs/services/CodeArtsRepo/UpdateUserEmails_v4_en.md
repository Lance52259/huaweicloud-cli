# UpdateUserEmails

This API is used to update an email address.

- Service: CodeArtsRepo (CodeArtsRepo)
- API Version: v4
- Request: `PUT /v4/user/emails`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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
hcloud CodeArtsRepo UpdateUserEmails/v4 --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "commit_email": "1@email.com",
  "created_at": "2025-03-27T14:17:11+08:00",
  "id": 21820,
  "is_default": true,
  "last_activity_on": "2025-05-17T00:00:00Z",
  "name": "tr8",
  "state": "active",
  "updated_at": "2025-05-20T15:42:31.351+08:00",
  "username": "ac105e52a4764a4c8f29b306508f016d"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "400",
  "error_msg": "Invalid parameter."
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
