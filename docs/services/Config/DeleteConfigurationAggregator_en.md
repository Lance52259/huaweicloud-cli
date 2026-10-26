# DeleteConfigurationAggregator

This API is used to delete a resource aggregator.

- Service: Config (Config)
- API Version: v1
- Request: `DELETE /v1/resource-manager/domains/{{domain_id}}/aggregators/{{aggregator_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --aggregator_id
    required    string    path    Specifies the resource aggregator ID.
  --domain_id
    required    string    path    Specifies the domain ID.
```

## Examples

```bash
hcloud Config DeleteConfigurationAggregator --cli-profile=profileName --aggregator_id=value --domain_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
