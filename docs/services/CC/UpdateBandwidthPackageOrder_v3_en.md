# UpdateBandwidthPackageOrder

This API is used to update a yearly/monthly bandwidth package order.

- Service: CC (CC)
- API Version: v3
- Request: `PUT /v3/{{domain_id}}/ccaas/bandwidth-packages/orders/{{order_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --order_id
    required    string    path    Order ID.
```

## Examples

```bash
hcloud CC UpdateBandwidthPackageOrder/v3 --cli-profile=profileName --domain_id=value --order_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 204) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 204)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
