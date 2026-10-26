# ListTrafficMirrorFilterRules

This API is used to query traffic mirror filter rules

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/traffic-mirror-filter-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    optional    string    query    Filter by action.
  --description
    optional    string    query    Filter by description.
  --destination_cidr_block
    optional    string    query    Filter by destination CIDR block.
  --destination_port_range
    optional    string    query    Filter by destination port range.
  --direction
    optional    string    query    Filter by direction.
  --id
    optional    string    query    Filter or sort by ID.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --priority
    optional    string    query    Filter by priority.
  --protocol
    optional    string    query    Filter by protocol.
  --source_cidr_block
    optional    string    query    Filter by source CIDR block.
  --source_port_range
    optional    string    query    Filter by source port range.
  --traffic_mirror_filter_id
    optional    string    query    Filter by traffic mirror filter ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListTrafficMirrorFilterRules/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListTrafficMirrorFilterRules/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "action": "value",
    "description": "value",
    "destination_cidr_block": "value",
    "destination_port_range": "value",
    "direction": "value",
    "id": "value",
    "limit": 1,
    "marker": "value",
    "priority": "value",
    "protocol": "value",
    "source_cidr_block": "value",
    "source_port_range": "value",
    "traffic_mirror_filter_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListTrafficMirrorFilterRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  traffic_mirror_filter_rules.[N].id
    string    Traffic mirror filter rule ID
  traffic_mirror_filter_rules.[N].project_id
    string    Project ID
  traffic_mirror_filter_rules.[N].description
    string    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filter_rules.[N].traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_filter_rules.[N].direction
    string    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  traffic_mirror_filter_rules.[N].source_cidr_block
    string    Source CIDR block of the mirrored traffic
  traffic_mirror_filter_rules.[N].destination_cidr_block
    string    Destination CIDR block of the mirrored traffic
  traffic_mirror_filter_rules.[N].source_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter_rules.[N].destination_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter_rules.[N].ethertype
    string    IP address version of the mirrored traffic
    The value can be IPv4 or IPv6.
  traffic_mirror_filter_rules.[N].protocol
    string    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  traffic_mirror_filter_rules.[N].action
    string    Whether to accept or reject traffic
    The value can be accept or reject.
  traffic_mirror_filter_rules.[N].priority
    integer    Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  traffic_mirror_filter_rules.[N].created_at
    string    Time when a traffic mirror filter rule is created
  traffic_mirror_filter_rules.[N].updated_at
    string    Time when a traffic mirror filter rule is updated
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
    "previous_marker": "3daa97b5-ad58-477d-86a5-52b65257f94b"
  },
  "request_id": "38719a68-c7c1-4fe1-bf12-4bb049349174",
  "traffic_mirror_filter_rules": [
    {
      "action": "accept",
      "created_at": "2023-02-17T08:42:44Z",
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv4",
      "id": "3daa97b5-ad58-477d-86a5-52b65257f94b",
      "priority": 16,
      "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
      "protocol": "ICMPV6",
      "traffic_mirror_filter_id": "b765ba87-c0b4-4f1a-9ec3-d5b1d1ddb137",
      "updated_at": "2023-02-17T08:42:44Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
