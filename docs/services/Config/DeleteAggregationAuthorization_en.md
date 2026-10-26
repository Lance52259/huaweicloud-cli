# DeleteAggregationAuthorization

This API is used to delete authorization for a specific resource aggregator account.

- Service: Config (Config)
- API Version: v1
- Request: `DELETE /v1/resource-manager/domains/{{domain_id}}/aggregators/aggregation-authorization/{{authorized_account_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --authorized_account_id
    required    string    path    Specifies the ID of the authorized resource aggregator account.
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud Config DeleteAggregationAuthorization --cli-profile=profileName --authorized_account_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
