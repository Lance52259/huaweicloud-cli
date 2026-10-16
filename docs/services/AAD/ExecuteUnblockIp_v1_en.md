# ExecuteUnblockIp

Executing Unblocking Ip

- Service: AAD (AAD)
- API Version: v1
- Request: `POST /v1/unblockservice/{{domain_id}}/unblock`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    domain id
  --ip
    required    string    body    ip
  --blocking_time
    optional    integer    body    blocking time
```

## Examples

```bash
hcloud AAD ExecuteUnblockIp/v1 --cli-profile=profileName --domain_id=value --ip=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  error_code
    string    error code
  message
    string    error message
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error_code": "200 OK",
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
