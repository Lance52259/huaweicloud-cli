# DeletePendingAggregationRequest

This API is used to delete pending authorization requests.

- Service: Config (Config)
- API Version: v1
- Request: `DELETE /v1/resource-manager/domains/{{domain_id}}/aggregators/pending-aggregation-request/{{requester_account_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Specifies the domain ID.
  --requester_account_id
    required    string    path    Specifies the ID of the account that requests data aggregation.
```

## Examples

```bash
hcloud Config DeletePendingAggregationRequest --cli-profile=profileName --domain_id=value --requester_account_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
