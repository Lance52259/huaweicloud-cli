# ListTrafficMirrorSessions

This API is used to query traffic mirror sessions

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/traffic-mirror-sessions`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --created_at
    optional    string    query    Sort by creation time.
  --description
    optional    string    query    Filter by traffic mirror session description.
  --enabled
    optional    string    query    Filter by parameter 'enabled'.
  --id
    optional    string    query    Filter or sort by traffic mirror session ID.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter or sort by traffic mirror session name.
  --packet_length
    optional    string    query    Filter by maximum transmission unit (MTU).
  --priority
    optional    string    query    Filter by traffic mirroring session priority.
  --traffic_mirror_filter_id
    optional    string    query    Filter by traffic mirror filter ID
  --traffic_mirror_target_id
    optional    string    query    Filter by traffic mirror target ID.
  --traffic_mirror_target_type
    optional    string    query    Filter by traffic mirror target type.
  --type
    optional    string    query    Filter by traffic mirror source type.
  --updated_at
    optional    string    query    Sort by update time.
  --virtual_network_id
    optional    string    query    Filter by VNI.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListTrafficMirrorSessions/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListTrafficMirrorSessions/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_at": "value",
    "description": "value",
    "enabled": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "packet_length": "value",
    "priority": "value",
    "traffic_mirror_filter_id": "value",
    "traffic_mirror_target_id": "value",
    "traffic_mirror_target_type": "value",
    "type": "value",
    "updated_at": "value",
    "virtual_network_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListTrafficMirrorSessions/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  traffic_mirror_sessions.[N].id
    string    Traffic mirror session ID
  traffic_mirror_sessions.[N].project_id
    string    Project ID
  traffic_mirror_sessions.[N].name
    string    Traffic mirror session name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  traffic_mirror_sessions.[N].description
    string    Description of a traffic mirror session
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_sessions.[N].traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_sessions.[N].traffic_mirror_sources.[N]
    array<string>    Mirror source IDs. An elastic network interface can be used as a mirror source.
    Each mirror session can have up to 10 mirror sources by default.
  traffic_mirror_sessions.[N].traffic_mirror_target_id
    string    Mirror target ID
  traffic_mirror_sessions.[N].traffic_mirror_target_type
    string    Mirror target type
    The value can be eni (elastic network interface) or elb (private network load balancer).
  traffic_mirror_sessions.[N].virtual_network_id
    integer    VNI, which is used to distinguish mirrored traffic of different sessions.
    Value range: 0-16777215. Default value: 1
  traffic_mirror_sessions.[N].packet_length
    integer    Maximum transmission unit (MTU)
    Value range: 1-1460
    Default value: 96
  traffic_mirror_sessions.[N].priority
    integer    Mirror session priority
    Value range: 1-32766
  traffic_mirror_sessions.[N].enabled
    boolean    Whether to enable a mirror session
    The value can be true or false.
    Default value: false
  traffic_mirror_sessions.[N].type
    string    Supported mirror source type
    The value can be eni (elastic network interface).
  traffic_mirror_sessions.[N].created_at
    string    Time when a traffic mirror session is created
  traffic_mirror_sessions.[N].updated_at
    string    Time when the traffic mirror session is updated
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "page_info": {
    "current_count": 1,
    "previous_marker": "6cc12480-5a92-4aed-99fb-07c52cc98961"
  },
  "request_id": "f87354b7-eecd-4b64-87f6-bfd6430e33bd",
  "traffic_mirror_sessions": [
    {
      "created_at": "2023-03-14T08:44:12Z",
      "description": "",
      "enabled": true,
      "id": "6cc12480-5a92-4aed-99fb-07c52cc98961",
      "name": "test-session",
      "packet_length": 96,
      "priority": 9,
      "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
      "traffic_mirror_filter_id": "b765ba87-c0b4-4f1a-9ec3-d5b1d1ddb137",
      "traffic_mirror_sources": [
        "6134900d-31a6-4b71-8453-dbca7f26982a"
      ],
      "traffic_mirror_target_id": "029ab12b-dc38-4228-b146-44975bf55250",
      "traffic_mirror_target_type": "eni",
      "type": "eni",
      "updated_at": "2023-03-14T08:44:12Z",
      "virtual_network_id": 1
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
