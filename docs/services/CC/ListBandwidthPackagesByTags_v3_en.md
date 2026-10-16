# ListBandwidthPackagesByTags

Querying Bandwidth Packages by Tag

- Service: CC (CC)
- API Version: v3
- Request: `POST /v3/{{domain_id}}/ccaas/bandwidth-packages/filter`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --tags.[N].key
    required    string    body    Tag key. The key can contain a maximum of 128 Unicode characters, including letters, digits, hyphens (-), and underscores (_).
  --tags.[N].values.[N]
    required    array<string>    body    List of values with the same key.
```

## Examples

1. Run `hcloud CC ListBandwidthPackagesByTags/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListBandwidthPackagesByTags/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "tags": [
      {
        "key": "value",
        "values": [
          {}
        ]
      }
    ]
  },
  "path": {
    "domain_id": "value"
  }
}
```

```bash
hcloud CC ListBandwidthPackagesByTags/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "bandwidth_packages": [
    {
      "admin_state_up": true,
      "bandwidth": 5,
      "billing_mode": "3",
      "charge_mode": "bandwidth",
      "created_at": "2023-09-20T08:37:15Z",
      "description": "",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "XXXXX",
      "interflow_mode": "Area",
      "local_area_id": "Chinese-Mainland",
      "name": "test_bwp_name",
      "order_id": "",
      "product_id": "",
      "project_id": "XXX",
      "remote_area_id": "Chinese-Mainland",
      "resource_id": "",
      "resource_type": "",
      "spec_code": "bandwidth.cmtocm",
      "status": "ACTIVE",
      "tags": [
        {
          "key": "key1",
          "value": "value1"
        },
        {
          "key": "key2",
          "value": "value2"
        }
      ],
      "updated_at": "2023-09-20T08:37:15Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "request_id": "61126320a1802d5c6444f9d2d76526c2"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
