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
  --global_connection_bandwidth_id
    optional    array    query    Bandwidth package IDs.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
  --is_cross_region
    optional    boolean    query    Whether there are different regions.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --name
    optional    array    query    The resource name used for query. Multiple names can be specified for query.
  --sort_dir
    optional    string    query    Whether the resources are sorted in ascending or descending order. **asc** indicates the ascending order and **desc** indicates the descending order.
  --sort_key
    optional    string    query    Field for sorting.
  --state
    optional    array    query    Central network connection status. Multiple statuses can be queried.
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
    "central_network_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "bandwidth_type": "value",
    "connection_type": "value",
    "global_connection_bandwidth_id": [
      "cb2c2ae5-cbda-476b-8243-01c09973552f"
    ],
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "is_cross_region": [
      true,
      false
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "name": [
      "name"
    ],
    "sort_dir": "asc",
    "sort_key": "id",
    "state": [
      "available"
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

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID.
  page_info.next_marker
    string    Backward pagination identifier.
  page_info.previous_marker
    string    Forward pagination identifier.
  page_info.current_count
    integer    Number of the resources in the current list.
  central_network_connections.[N]
    array<string>    Connection on the central network.
```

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
