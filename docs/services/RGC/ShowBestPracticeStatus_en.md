# ShowBestPracticeStatus

This API is used to query the status of the latest governance maturity check.

- Service: RGC (RGC)
- API Version: v1
- Request: `GET /v1/best-practice/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud RGC ShowBestPracticeStatus --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  operation_id
    string    Operation ID.
  status
    string    Status such as ongoing, succeeded, or failed.
  percentage_complete
    integer    Check progress.
  error_messages.[N]
    array<string>    Error message.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_messages": [],
  "operation_id": "string",
  "percentage_complete": 100,
  "status": "succeeded"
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
