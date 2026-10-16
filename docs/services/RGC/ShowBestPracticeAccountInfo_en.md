# ShowBestPracticeAccountInfo

This API is used to query details about the governance maturity account.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/best-practice/account-info`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
```

## Examples

```bash
hcloud RGC ShowBestPracticeAccountInfo --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "account_type": "Maximum_Premium",
  "current_time": "2025-08-14T09:18:19.966Z",
  "effective_expiration_time": "2025-12-05T11:11:54.608Z",
  "effective_start_time": "2024-12-05T11:11:54.608Z"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "string",
      "error_msg": "string"
    }
  ],
  "encoded_authorization_message": "string",
  "error_code": "string",
  "error_msg": "string",
  "request_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
