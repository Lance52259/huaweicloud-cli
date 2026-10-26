# CreateAkSk

Create an AK/SK.

- Service: APM (APM)
- API Version: v1
- Request: `POST /v1/apm2/access-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --descp
    optional    string    body    Description.
```

## Examples

```bash
hcloud APM CreateAkSk --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "ak": "vca******04j",
  "sk": "ktns******6iq6t9m"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
