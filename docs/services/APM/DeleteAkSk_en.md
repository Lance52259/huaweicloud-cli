# DeleteAkSk

This API is used to delete an AK/SK.

- Service: APM (APM)
- API Version: v1
- Request: `DELETE /v1/apm2/access-keys/{{ak}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --ak
    required    string    path    AK to be deleted.
```

## Examples

```bash
hcloud APM DeleteAkSk --cli-profile=profileName --ak=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ak": "vca******04j"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
