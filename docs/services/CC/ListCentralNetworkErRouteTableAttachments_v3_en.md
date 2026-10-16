# ListCentralNetworkErRouteTableAttachments

This API is used to query the list of enterprise router route tables as attachments on a central network.

Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/gcn/central-network/{{central_network_id}}/er-route-table-attachments`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --central_network_id
    required    string    path    Central network ID.
  --domain_id
    required    string    path    Account ID.
  --attachment_instance_id.[N]
    optional    array<string>    query    Attachment ID.
  --id.[N]
    optional    array<string>    query    Resource ID. Multiple IDs can be queried.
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

1. Run `hcloud CC ListCentralNetworkErRouteTableAttachments/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCentralNetworkErRouteTableAttachments/v3 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "central_network_id": "value",
    "domain_id": "value"
  },
  "query": {
    "attachment_instance_id.[N]": [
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
    "sort_dir": "value",
    "sort_key": "value",
    "state.[N]": [
      "value1"
    ]
  }
}
```

```bash
hcloud CC ListCentralNetworkErRouteTableAttachments/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "central_network_er_route_table_attachments": [
    {
      "approved_state": "APPROVING",
      "attached_er_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "attached_er_table_project_id": "XXX",
      "attached_er_table_region_id": "region-abc",
      "attached_er_table_site_code": "site-abc",
      "bandwidth_size": 20,
      "bandwidth_type": "BandwidthPackage",
      "central_network_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "central_network_plane_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "created_at": "2023-10-09T10:09:28.908Z",
      "description": "description",
      "domain_id": "XXX",
      "enterprise_router_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "enterprise_router_project_id": "XXX",
      "enterprise_router_region_id": "region-abc",
      "enterprise_router_site_code": "site-abc",
      "enterprise_router_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "global_connection_bandwidth_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "hosted_cloud": "HWCloud",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "is_frozen": false,
      "name": "name",
      "reason": "APPROVING",
      "state": "AVAILABLE",
      "updated_at": "2023-10-09T10:09:28.908Z"
    }
  ],
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
