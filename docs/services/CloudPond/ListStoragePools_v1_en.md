# ListStoragePools

This API is used to list storage pools.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:storagePool:list](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/storage-pools`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID in the path
  --edge_site_id
    optional    string    query    Edge site ID
  --limit
    optional    integer    query    Page size
  --marker
    optional    string    query    Pagination identifier
  --sort_dir.[N]
    optional    array<string>    query    Sorting order. The options are as follows:
    - desc: descending order
    - asc: ascending order
  --sort_key.[N]
    optional    array<string>    query    Pagination identifier
```

## Examples

1. Run `hcloud CloudPond ListStoragePools/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListStoragePools/v1 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "edge_site_id": "value",
    "limit": 1,
    "marker": "value",
    "sort_dir.[N]": [
      "value1"
    ],
    "sort_key.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CloudPond ListStoragePools/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1
  },
  "storage_pools": [
    {
      "assigned_size": 36,
      "capacity": 144,
      "created_at": "2022-01-18T02:56:02.76091Z",
      "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
      "effected_at": "2022-01-19T02:59:25Z",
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
      "resource_spec_code": "ies.blockstorage.gear1",
      "status": "AVAILABLE",
      "storage_type": "SAS",
      "updated_at": "2022-01-18T02:59:56.5601Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
