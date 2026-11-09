# ListVifPeerDetections

This API is used to query information about multiple connectivity detection tasks for a virtual interface peer, including the task ID, start time, end time, status, and packet loss rate.

- Service: DC (DC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/dcaas/vif-peer-detections`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --limit
    optional    integer    query    Specifies the number of records returned on each page.
    Value range: 1 to 2000
  --marker
    optional    string    query    Specifies the ID of the last resource record on the previous page. If this parameter is left blank, the first page is queried.
    This parameter must be used together with **limit**.
  --offset
    optional    integer    query    Specifies the pagination offset.
  --page_reverse
    optional    boolean    query    Specifies the pagination parameter.
  --sort_dir
    optional    array    query    Specifies the sorting order of returned results. There are two options: **asc** (default) and **desc**.
  --sort_key
    optional    string    query    Specifies the sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud DC ListVifPeerDetections --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud DC ListVifPeerDetections --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 10,
    "marker": "7f7f738f-453c-40b1-be26-28e7b9e390c1",
    "offset": 1,
    "page_reverse": true,
    "sort_dir": [
      "value1"
    ],
    "sort_key": [
      "id"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud DC ListVifPeerDetections --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Specifies the request ID.
  vif_peer_detections.[N].id
    string    Specifies the ID of the connectivity detection task for the virtual interface peer.
  vif_peer_detections.[N].vif_peer_id
    string    Specifies the ID of the virtual interface peer.
  vif_peer_detections.[N].project_id
    string    Specifies the tenant ID.
  vif_peer_detections.[N].domain_id
    string    Specifies the account ID.
  vif_peer_detections.[N].start_time
    string    Specifies when the detection was started.
  vif_peer_detections.[N].end_time
    string    Specifies when the detection was ended.
  vif_peer_detections.[N].status
    string    Specifies the detection status. The value can be:
    - **processing**: The detection is in progress.
    - **complete**: The detection is complete.
    - **error**: The detection exits unexpectedly.
  vif_peer_detections.[N].loss_ratio
    integer    Specifies the packet loss rate.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "string",
  "vif_peer_detections": [
    {
      "domain_id": "221d3417d0a74b2dbac5611818e23456",
      "end_time": "2025-07-05 15:15:14",
      "id": "dc3ddc64-3305-4334-b0dc-7943d0789660",
      "loss_ratio": 0,
      "project_id": "221d3417d0a74b2dbac5611818e23456",
      "start_time": "2025-07-05 15:11:14",
      "status": "processing",
      "vif_peer_id": "5a7abd33-7b9e-4c70-b721-ceb05ded5465"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
