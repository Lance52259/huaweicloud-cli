# ListShareBandwidthTypes

Queries the shared bandwidth type list of a specified tenant.

- Service: EIP (EIP)
- API Version: v3
- Request: `GET /v3/{{project_id}}/eip/share-bandwidth-types`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --bandwidth_type
    optional    string    query    bandwidth type.
  --fields
    optional    array<string>    query    The format is \"fields=id&fields=bandwidth_type&...\"，supported field：id/bandwidth_type/name_en/name_zh/created_at/update_at/public_border_group/description
  --id
    optional    string    query    ID of the supported bandwidth type.
  --limit
    optional    integer    query    number of returned items on each pageValue range: 0-2000, where 2000 is the difference item of a site. The specific value is determined by the site.
  --marker
    optional    string    query    ID of the resource at the start of the page query. If the value is empty, the resource at the first page is queried
  --name_en
    optional    string    query    English description of the bandwidth type
  --name_zh
    optional    string    query    Chinese description of the bandwidth type
  --offset
    optional    integer    query    Start resource sequence number of the page-based query
  --public_border_group
    optional    string    query    indicates the location of the bandwidth type, which can be the central site or edge site.
  --sort_dir
    optional    string    query    Sort direction
     Value range：asc、desc
  --sort_key
    optional    string    query    Sort in the form of "sort_key=id&sort_dir=asc"
     Supported fields：id/bandwidth_type/public_border_group
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud EIP ListShareBandwidthTypes/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud EIP ListShareBandwidthTypes/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "bandwidth_type": "value",
    "fields": [
      "value1"
    ],
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name_en": "value",
    "name_zh": "value",
    "offset": 1,
    "public_border_group": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud EIP ListShareBandwidthTypes/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  share_bandwidth_types.[N].id
    string    ID of the supported bandwidth type
  share_bandwidth_types.[N].bandwidth_type
    string    bandwidth type
  share_bandwidth_types.[N].public_border_group
    string    central site or edge site, which is displayed by default.
  share_bandwidth_types.[N].created_at
    string    create time
  share_bandwidth_types.[N].updated_at
    string    update time
  share_bandwidth_types.[N].name_en
    string    indicates the English description of the bandwidth type.
  share_bandwidth_types.[N].name_zh
    string    Chinese description of the bandwidth type.
  share_bandwidth_types.[N].description
    string    description of the bandwidth type
  request_id
    string    Request ID
  page_info.previous_marker
    string    indicates the marker value of the previous page when the page is turned.
  page_info.next_marker
    string    indicates the marker value of the next page when the page is turned.
  page_info.current_count
    integer    total number of data on the current page
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 2,
    "previous_marker": "1b478471-eaf1-4a71-9c77-edba89f62016"
  },
  "request_id": "07f05e3d-b688-43f8-bda2-e9d10d2352e9",
  "share_bandwidth_types": [
    {
      "bandwidth_type": "share",
      "created_at": "2021-09-29T04:19:22Z",
      "description": null,
      "id": "1b478471-eaf1-4a71-9c77-edba89f62016",
      "name_en": "share_bandwidth_type",
      "name_zh": "Center Bandwidth Type",
      "public_border_group": "center",
      "updated_at": "2021-09-29T04:19:22Z"
    },
    {
      "bandwidth_type": "edgeshare",
      "created_at": "2021-09-29T04:19:22Z",
      "description": null,
      "id": "2bbb2990-e908-46a7-b664-03d3084af032",
      "name_en": "edge_share_bandwidth_type",
      "name_zh": "Edge Bandwidth Type",
      "public_border_group": "az1",
      "updated_at": "2021-09-29T04:19:22Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
