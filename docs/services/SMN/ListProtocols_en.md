# ListProtocols

This API is used to query the list of protocols supported by SMN.

- Service: SMN (SMN)
- API Version: v2
- Request: `GET /v2/notifications/protocols`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud SMN ListProtocols --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Unique request ID.
  protocols.[N]
    array<string>    Protocol list.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "protocols": [
    "http",
    "https",
    "sms",
    "email"
  ],
  "request_id": "57fbbbfe41054fac8d3b12aa8a670e6e"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
