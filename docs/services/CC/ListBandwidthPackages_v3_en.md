# ListBandwidthPackages

This API is used to query the bandwidth package list.

Parameters **marker** and **limit** are used for pagination query. The two parameters take effect only when they are used together.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/bandwidth-packages`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --domain_id
    required    string    path    Account ID.
  --billing_mode.[N]
    optional    array<string>    query    Billing mode used to query bandwidth packages.
  --cloud_connection_id.[N]
    optional    array<string>    query    Cloud connection IDs.
  --enterprise_project_id.[N]
    optional    array<string>    query    Enterprise project IDs.
  --id.[N]
    optional    array<string>    query    Resource ID. Multiple IDs can be queried.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name.[N]
    optional    array<string>    query    The resource name used for query. Multiple names can be specified for query.
  --resource_id.[N]
    optional    array<string>    query    Resource ID used to query bandwidth packages.
  --status.[N]
    optional    array<string>    query    Bandwidth package status.
    
    **ACTIVE**: Bandwidth packages are available.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListBandwidthPackages/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListBandwidthPackages/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "domain_id": "value"
  },
  "query": {
    "billing_mode.[N]": [
      "value1"
    ],
    "cloud_connection_id.[N]": [
      "value1"
    ],
    "enterprise_project_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "resource_id.[N]": [
      "value1"
    ],
    "status.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListBandwidthPackages/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
      "tags": [],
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
