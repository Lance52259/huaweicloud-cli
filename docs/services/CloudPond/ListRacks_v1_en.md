# ListRacks

This API is used to list racks.
[- This API supports fine-grained permissions for enterprise projects. For details, see ies:region:list](tag:hws).

- Service: CloudPond (CloudPond)
- API Version: v1
- Request: `GET /v1/{{domain_id}}/racks`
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

1. Run `hcloud CloudPond ListRacks/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CloudPond ListRacks/v1 --skeleton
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
hcloud CloudPond ListRacks/v1 --cli-profile=profileName --cli-jsonInput=request.json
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
  "racks": [
    {
      "compute_unit": [
        {
          "count": 4,
          "flavor_type": "C6"
        },
        {
          "count": 1,
          "flavor_type": "Pi2"
        }
      ],
      "created_at": "2022-01-18T02:56:02.759098Z",
      "description": null,
      "edge_site_id": "a4a36874-c41b-4295-9fd5-6823864fd564",
      "effected_at": "2022-01-19T02:59:25Z",
      "id": "fe89570e-da65-4a4d-a64b-03231257dd96",
      "market_options": {
        "charge_mode": "prepaid",
        "prepaid_options": {
          "order_id": "CS2201181056V3SK6",
          "pay_mode": "FULL",
          "product_id": "OFFI645544463633592326"
        }
      },
      "name": "basic-absuv",
      "rack_category_id": "47ac059f-5df3-422b-b08a-eabba8c01980",
      "rack_info": {
        "has_lock": true,
        "power": 6000,
        "size": "600mm*1200mm*2000mm"
      },
      "rack_location_no": "rack_location_no",
      "rack_sn_no": "rack_sn_no",
      "rack_type": "BASIC",
      "status": "AVAILABLE",
      "storage_assigned_size": 36,
      "storage_unit": {
        "capacity": 144,
        "count": 1,
        "flavor_type": "string",
        "gears": [
          36,
          72,
          108,
          144
        ],
        "storage_type": "SAS"
      },
      "updated_at": "2022-01-18T02:59:56.559151Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
