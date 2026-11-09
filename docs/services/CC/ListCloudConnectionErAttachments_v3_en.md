# ListCloudConnectionErAttachments

This API is used to query the enterprise router attachments on a cloud connection.
Parameters **marker** and **limit** are used for pagination query. The default value of **limit** is **0**. If **marker** is not specified, the first data record is returned.

- Service: CC (CC)
- API Version: v3
- Request: `GET /v3/{{domain_id}}/ccaas/cloud-connection/{{cloud_connection_id}}/er-attachments`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --cloud_connection_id
    required    string    path    Cloud connection ID.
  --domain_id
    required    string    path    Account ID.
  --id
    optional    array    query    Resource ID. Multiple IDs can be queried.
  --limit
    optional    integer    query    Number of records returned on each page.
    The value ranges from 1 to 2000.
  --marker
    optional    string    query    Pagination query information. You can obtain the **marker** values from the response of the last API call. You can enter the **marker** value of the previous page or the next page. If you enter the **marker** value of the previous page, the previous page will be queried. If you enter the **marker** value of the next page, the next page will be queried. During pagination query, the query criteria, including the filters, sorting criteria, and the **limit** value, cannot be modified.
  --sort_dir
    optional    string    query    Whether the resources are sorted in ascending or descending order. **asc** indicates the ascending order and **desc** indicates the descending order.
  --sort_key
    optional    string    query    Field for sorting.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CC ListCloudConnectionErAttachments/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CC ListCloudConnectionErAttachments/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "cloud_connection_id": "b3983675-4c10-46b0-b451-ab2280b025d5",
    "domain_id": "f87a4b574ba18fbc43fcbdccdcdf48944caa"
  },
  "query": {
    "id": [
      "b30ce6ac-bc8f-02d3-6b43-175b950b0fc3"
    ],
    "limit": 10,
    "marker": "f4bb2b35-438d-42a1-a281-76f30794a0b0",
    "sort_dir": "asc",
    "sort_key": "id"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CC ListCloudConnectionErAttachments/v3 --cli-profile=profileName --cli-jsonInput=request.json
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
  er_attachments.[N]
    array<string>    Details about the enterprise router as an attachment of a cloud connection.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "er_attachments": [
    {
      "bandwidth_size": 20,
      "cloud_connection_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "cloud_connection_region_id": "cn-north-4",
      "cloud_connection_site_code": "cn-north-4",
      "created_at": "2024-06-05T07:08:09.479Z",
      "description": "description",
      "domain_id": "521bb3d98bed4c6c9ee8669bd0620f76",
      "er_attachment_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "er_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "er_project_id": "32f7402e18154ce5861c9989df956394",
      "er_region_id": "cn-north-4",
      "er_route_table_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "er_site_code": "cn-north-bj4",
      "global_connection_bandwidth_id": "a3bad42033b84e269e9bbdf67aa8e72b",
      "id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
      "name": "name",
      "state": "AVAILABLE",
      "updated_at": "2024-06-05T07:08:09.479Z"
    }
  ],
  "page_info": {
    "current_count": 1,
    "next_marker": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b",
    "previous_marker": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
  },
  "request_id": "a3bad420-33b8-4e26-9e9b-bdf67aa8e72b"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
