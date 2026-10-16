# ListRegionBandwidthPackageSpecifications

This API is used to query the specifications of bandwidth packages for communications across regions.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages/region-specifications`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --local_region_id
    optional    string    query    ID of a region for querying the list of multi-city bandwidth package configurations.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --remote_region_id
    optional    string    query    ID of another region for querying the list of multi-city bandwidth package configurations.
```

## Examples

1. Run `hcloud CC ListRegionBandwidthPackageSpecifications/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListRegionBandwidthPackageSpecifications/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "limit": 1,
    "local_region_id": "value",
    "marker": "value",
    "remote_region_id": "value"
  }
}
```

```bash
hcloud CC ListRegionBandwidthPackageSpecifications/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
    "current_count": 1,
    "next_marker": "XXX",
    "previous_marker": "XXX"
  },
  "region_specifications": [
    {
      "en_name": "name",
      "id": "XXX",
      "local_region_id": "region-abc",
      "name": "name",
      "remote_region_id": "region-abc",
      "spec_codes": [
        {
          "billing_mode": 1,
          "max_bandwidth": 100,
          "mim_bandwidth": 0,
          "spec_code": "bandwidth.abctoabc"
        }
      ]
    }
  ],
  "request_id": "XXX"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
