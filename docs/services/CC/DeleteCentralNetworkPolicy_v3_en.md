# DeleteCentralNetworkPolicy

This API is used to delete a central network policy. An applied policy cannot be deleted.

- Service: CC (CC)
- API Version: v3
- Request: `DELETE /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/policies/{{policy_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --policy_id
    required    string    path    Central network policy ID.
```

## Examples

```bash
hcloud CC DeleteCentralNetworkPolicy/v3 --cli-profile=profileName --central_network_id=value --domain_id=value --policy_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
