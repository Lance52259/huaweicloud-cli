# ShowAkSks

This API is used to query the AK/SK of a tenant.

- Service: APM (APM)
- API Version: v1
- Request: `GET /v1/apm2/access-keys`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
```

## Examples

```bash
hcloud APM ShowAkSks --cli-profile=profileName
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
      "gmt_create": "2020-11-26 16:51:08",
      "gmt_modify": "2021-03-27 11:02:50",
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
