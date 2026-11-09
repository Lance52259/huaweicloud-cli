# ListCentralNetworkAttachments

This API is used to query the list of central network attachments.

Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/attachments`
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
  --attachment_instance_id
    optional    array    query    Attachment ID.
  --attachment_instance_type
    optional    array    query    Attachment type. Multiple attachment types can be queried.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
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

Run `hcloud CC ListCentralNetworkAttachments/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworkAttachments/v3 --skeleton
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
    "attachment_instance_id": [
      "value1"
    ],
    "attachment_instance_type": [
      "available"
    ],
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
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
hcloud CC ListCentralNetworkAttachments/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  central_network_attachments.[N]
    array<string>    Details of the attachment on the central network.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_attachments": [
    {
      "attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attachment_instance_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attachment_instance_project_id": "XXX",
      "attachment_instance_region_id": "region-abc",
      "attachment_instance_site_code": "site-abc",
      "attachment_instance_type": "GDGW",
      "bandwidth_size": 20,
      "bandwidth_type": "BandwidthPackage",
      "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "created_at": "2023-10-09T10:13:57.962Z",
      "description": "description",
      "domain_id": "XXX",
      "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_project_id": "XXX",
      "enterprise_router_region_id": "region-abc",
      "enterprise_router_site_code": "site-abc",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "is_frozen": false,
      "name": "name",
      "specification_value": {
        "approved_state": "APPROVING",
        "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
        "hosted_cloud": "HWCloud",
        "reason": "string"
      },
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T10:13:57.962Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "8EDF12u71N...",
    "previous_marker": "8EDF12u71N..."
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
