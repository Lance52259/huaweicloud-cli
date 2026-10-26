# ShowPassphrase

This API is used to query the certificate passphrase of the secure transmission channel for a task.

- Service: SMS (SMS)
- API Version: v3
- Request: `GET /v3/tasks/{{task_id}}/passphrase`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --task_id
    required    string    path    Task ID.
```

## Examples

```bash
hcloud SMS ShowPassphrase --cli-profile=profileName --task_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    The task ID.
  passphrase
    string    The certificate passphrase of the secure transmission channel.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "passphrase": "********",
  "task_id": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxx0001"
}
```
### Error response example (HTTP 403)

```json
{
  "details": [
    {
      "error_code": "SMS.9004",
      "error_msg": "You do not have permission to perform action XXX on resource XXX."
    }
  ],
  "encoded_authorization_message": "XXXXXX",
  "error_code": "SMS.9004",
  "error_msg": "The current account does not have the permission to execute policy. You do not have permission to perform action XXX on resource XXX.",
  "error_param": [
    "You do not have permission to perform action XXX on resource XXX."
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
