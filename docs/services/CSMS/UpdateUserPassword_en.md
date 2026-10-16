# UpdateUserPassword

Changing a User Password.

- Service: CSMS (CSMS)
- API Version: v1
- Request: `POST /v1/csms/users/change-password`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --old_password
    required    string    body    Old password.
  --password
    required    string    body    New password.
```

## Examples

```bash
hcloud CSMS UpdateUserPassword --cli-profile=profileName --old_password=value --password=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  user_id
    string    User ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "user_id": "20210621095935811-5E16-6B3060..."
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
