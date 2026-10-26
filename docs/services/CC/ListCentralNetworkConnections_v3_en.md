# ListCentralNetworkConnections

This API is used to query the list of central network connections.

Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/connections`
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
  --bandwidth_type
    optional    string    query    Bandwidth type. The bandwidth types are as follows:
    
    - **BandwidthPackage**: A global connection bandwidth billed by fixed bandwidth is required, and cross-site connection bandwidths are assigned from the global connection bandwidth.
    - **TestBandwidth**: The test bandwidth is free. Only the minimum bandwidth is used for testing cross-region connectivity.
  --connection_type
    optional    string    query    Connection type.
  --global_connection_bandwidth_id.[N]
    optional    array<string>    query    Bandwidth package IDs.
  --id.[N]
    optional    array<string>    query    Resource ID. Multiple IDs can be queried.
  --is_cross_region
    optional    boolean    query    Whether there are different regions.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name.[N]
    optional    array<string>    query    The resource name used for query. Multiple names can be specified for query.
  --sort_dir
    optional    string    query    Whether the resources are sorted in ascending or descending order. **asc** indicates the ascending order and **desc** indicates the descending order.
  --sort_key
    optional    string    query    Field for sorting.
  --state.[N]
    optional    array<string>    query    Central network connection status. Multiple statuses can be queried.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCentralNetworkConnections/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworkConnections/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  },
  "query": {
    "bandwidth_type": "value",
    "connection_type": "value",
    "global_connection_bandwidth_id.[N]": [
      "value1"
    ],
    "id.[N]": [
      "value1"
    ],
    "is_cross_region": true,
    "limit": 1,
    "marker": "value",
    "name.[N]": [
      "value1"
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "state.[N]": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCentralNetworkConnections/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_connections": [
    {
      "bandwidth_type": "TestBandwidth",
      "central_network_id": "43ad756e-2780-463e-a8ed-27a5bd77b7a7",
      "central_network_plane_id": "238f60d5-ed1a-4508-8473-45509c530c8f",
      "connection_point_pair": [
        {
          "id": "1c233723-234c-4b50-8fba-7072b4c6aa1a",
          "instance_id": "d238dd85-f769-485b-aa05-d20e1d3889df",
          "project_id": "XXX",
          "region_id": "region-abc",
          "site_code": "region-abc",
          "type": "ER"
        },
        {
          "id": "8641d7f0-bd0c-49fe-8b70-3649cd7dd9b1",
          "instance_id": "96abbb18-4a77-4103-aa8e-b1c836154282",
          "project_id": "XXX",
          "region_id": "region-abc",
          "site_code": "region-abc",
          "type": "ER"
        }
      ],
      "connection_type": "ER-ER",
      "created_at": "2023-10-09T08:02:43.31Z",
      "domain_id": "XXX",
      "enterprise_project_id": "0",
      "id": "eb350a5c-06c1-4b12-9ae4-3820f31faaa0",
      "is_frozen": false,
      "name": "er-connection",
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T08:02:43.307Z"
    }
  ],
  "page_info": {
    "current_count": 1
  },
  "request_id": "0050ea65af7e190d9a791d9e69f28e63"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
