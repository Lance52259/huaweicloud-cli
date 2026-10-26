# ListTrafficMirrorFilters

This API is used to query traffic mirror filters

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/traffic-mirror-filters`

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
    optional    string    query    Filter by description.
  --id
    optional    string    query    Filter or sort by ID.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    string    query    Filter or sort by name.
  --updated_at
    optional    string    query    Sort by update time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListTrafficMirrorFilters/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListTrafficMirrorFilters/v3 --skeleton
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
    "id": "value",
    "limit": 1,
    "marker": "value",
    "name": "value",
    "updated_at": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListTrafficMirrorFilters/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  traffic_mirror_filters.[N].id
    string    Traffic mirror filter ID
  traffic_mirror_filters.[N].project_id
    string    Project ID
  traffic_mirror_filters.[N].description
    string    Description of a traffic mirror filter
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filters.[N].name
    string    Traffic mirror filter name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  traffic_mirror_filters.[N].ingress_rules.[N].id
    string    Traffic mirror filter rule ID
  traffic_mirror_filters.[N].ingress_rules.[N].project_id
    string    Project ID
  traffic_mirror_filters.[N].ingress_rules.[N].description
    string    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filters.[N].ingress_rules.[N].traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_filters.[N].ingress_rules.[N].direction
    string    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  traffic_mirror_filters.[N].ingress_rules.[N].source_cidr_block
    string    Source CIDR block of the mirrored traffic
  traffic_mirror_filters.[N].ingress_rules.[N].destination_cidr_block
    string    Destination CIDR block of the mirrored traffic
  traffic_mirror_filters.[N].ingress_rules.[N].source_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filters.[N].ingress_rules.[N].destination_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filters.[N].ingress_rules.[N].ethertype
    string    IP address version of the mirrored traffic
    The value can be IPv4 or IPv6.
  traffic_mirror_filters.[N].ingress_rules.[N].protocol
    string    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  traffic_mirror_filters.[N].ingress_rules.[N].action
    string    Whether to accept or reject traffic
    The value can be accept or reject.
  traffic_mirror_filters.[N].ingress_rules.[N].priority
    integer    Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  traffic_mirror_filters.[N].ingress_rules.[N].created_at
    string    Time when a traffic mirror filter rule is created
  traffic_mirror_filters.[N].ingress_rules.[N].updated_at
    string    Time when a traffic mirror filter rule is updated
  traffic_mirror_filters.[N].egress_rules.[N].id
    string    Traffic mirror filter rule ID
  traffic_mirror_filters.[N].egress_rules.[N].project_id
    string    Project ID
  traffic_mirror_filters.[N].egress_rules.[N].description
    string    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filters.[N].egress_rules.[N].traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_filters.[N].egress_rules.[N].direction
    string    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  traffic_mirror_filters.[N].egress_rules.[N].source_cidr_block
    string    Source CIDR block of the mirrored traffic
  traffic_mirror_filters.[N].egress_rules.[N].destination_cidr_block
    string    Destination CIDR block of the mirrored traffic
  traffic_mirror_filters.[N].egress_rules.[N].source_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filters.[N].egress_rules.[N].destination_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filters.[N].egress_rules.[N].ethertype
    string    IP address version of the mirrored traffic
    The value can be IPv4 or IPv6.
  traffic_mirror_filters.[N].egress_rules.[N].protocol
    string    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  traffic_mirror_filters.[N].egress_rules.[N].action
    string    Whether to accept or reject traffic
    The value can be accept or reject.
  traffic_mirror_filters.[N].egress_rules.[N].priority
    integer    Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  traffic_mirror_filters.[N].egress_rules.[N].created_at
    string    Time when a traffic mirror filter rule is created
  traffic_mirror_filters.[N].egress_rules.[N].updated_at
    string    Time when a traffic mirror filter rule is updated
  traffic_mirror_filters.[N].created_at
    string    Time when a traffic mirror filter is created
  traffic_mirror_filters.[N].updated_at
    string    Time when a traffic mirror filter is updated
  traffic_mirror_filters.[N].type
    string    Definition:
      Mirror source type of a traffic mirror filter.
    Range:
      eni: elastic network interface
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
    "previous_marker": "180edd76-ab7e-4039-acc2-239ff89243e8"
  },
  "request_id": "05e4a009-74aa-47cb-8055-c3da26a51737",
  "traffic_mirror_filters": [
    {
      "created_at": "2022-08-29T06:22:01Z",
      "description": "new_filter",
      "egress_rules": [],
      "id": "59d2b2e7-0d35-41f7-a12e-f7699366cd21",
      "ingress_rules": [],
      "name": "test1",
      "project_id": "49a42f378df747bf8b8f6a70e25b63fb",
      "updated_at": "2022-08-29T06:22:01Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
