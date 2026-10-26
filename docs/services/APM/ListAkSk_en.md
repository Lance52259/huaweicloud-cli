# ListAkSk

This API is used to obtain the created AK/SK.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/openapi/systemmng/get-ak-sk-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud APM ListAkSk --cli-profile=profileName
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "access_ak_sk_models": [
    {
      "ak": "vca******04j",
      "descp": "auto create",
      "gmt_create": "2024-02-28 09:42:02",
      "gmt_create_timestamp": 1709084522000,
      "gmt_modify": "2024-02-28 09:42:02",
      "gmt_modify_timestamp": 1709084522000,
      "id": 1,
      "inner_domain_id": 1,
      "sk": "ktns******6iq6t9m",
      "status": "enable"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
