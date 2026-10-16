# ShowStoragePool

This API is used to query details about a storage pool.

- Service: CloudPond (CloudPond)
- API Version: v2
- Request: `GET /v2/{{domain_id}}/storage-pools/{{id}}`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --id
    required    string    path    Storage pool ID
```

## Examples

```bash
hcloud CloudPond ShowStoragePool/v2 --cli-profile=profileName --domain_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "storage_pool": {
    "assigned_size": 36,
    "capacity": 144,
    "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
    "id": "d70a8f73-edef-4b71-beb3-7dbc22f0365e",
    "market_options": {
      "charge_mode": "prepaid",
      "prepaid_options": {
        "order_id": "CS2201181056V3SK6",
        "pay_mode": "FULL",
        "product_id": "OFFI644832402269233154"
      }
    },
    "name": "SAS-ojoiv",
    "product_info": {
      "cloud_service_type": "hws.service.type.ies",
      "resource_spec_code": "ies.blockstorage.gear1",
      "resource_type": "hws.resource.type.iesvolume"
    },
    "status": "AVAILABLE",
    "storage_type": "SAS"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
