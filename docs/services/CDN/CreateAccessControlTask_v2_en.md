# CreateAccessControlTask

This API is used to create a URL blocking or unblocking task. To use this API, submit a service ticket.
- A single tenant can call this API 10 times per second.

- Service: CDN (CDN)
- API Version: v2
- Request: `POST /v1.0/cdn/content/access-control-urls/{{action}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --action
    required    string    path    **Definition**
    Operation type.
    **Constraints**
    N/A
    **Range**
    - **ban**: blocking
    - **unban**: unblocking
    
    **Default Value**
    N/A
  --access_control_urls.urls.[N]
    required    array<string>    body    A URL must contain http:// or https://. Enter up to 1,000 URLs.
  --access_control_urls.ban_duration
    optional    integer    body    Number of days for blocking URLs. The default value is 7 days. The value ranges from 1 to 30.
```

## Examples

1. Run `hcloud CDN CreateAccessControlTask/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CDN CreateAccessControlTask/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "access_control_urls": {
      "ban_duration": 1,
      "urls": [
        {}
      ]
    }
  },
  "path": {
    "action": "value"
  }
}
```

```bash
hcloud CDN CreateAccessControlTask/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "71xxxxxxxxxxxxxxxxxxxxxxxxxxxxff"
}
```
### Error response example (HTTP 400)

```json
{
  "error": {
    "error_code": "CDN.0001",
    "error_msg": "Parameter error."
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
