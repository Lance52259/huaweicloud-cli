# BatchCreateTrafficMirrorFilterRules

This API is used to batch create traffic mirror filter rules

- Service: VPC (VPC)
- API Version: v3
- Request: `POST /v3/{{project_id}}/vpc/traffic-mirror-filters/{{traffic_mirror_filter_id}}/traffic-mirror-filter-rules/batch-create`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --traffic_mirror_filter_id
    required    string    path    traffic mirror filter ID
  --traffic_mirror_filter_rules.[N].action
    required    string    body    Whether to accept or reject traffic
    The value can be accept or reject.
  --traffic_mirror_filter_rules.[N].direction
    required    string    body    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  --traffic_mirror_filter_rules.[N].ethertype
    required    string    body    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL
  --traffic_mirror_filter_rules.[N].priority
    required    integer    body    Traffic Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  --traffic_mirror_filter_rules.[N].protocol
    required    string    body    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  --traffic_mirror_filter_rules.[N].description
    optional    string    body    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --traffic_mirror_filter_rules.[N].destination_cidr_block
    optional    string    body    Destination CIDR block of the mirrored traffic
  --traffic_mirror_filter_rules.[N].destination_port_range
    optional    string    body    Destination port range
    Value range: 1-65535
    Format: 80-200
  --traffic_mirror_filter_rules.[N].source_cidr_block
    optional    string    body    Source CIDR block of the mirrored traffic
  --traffic_mirror_filter_rules.[N].source_port_range
    optional    string    body    Source port range
    Value range: 1-65535
    Format: 80-200
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC BatchCreateTrafficMirrorFilterRules/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC BatchCreateTrafficMirrorFilterRules/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "traffic_mirror_filter_rules": [
      {
        "action": "string",
        "description": "string",
        "destination_cidr_block": "string",
        "destination_port_range": "string",
        "direction": "string",
        "ethertype": "string",
        "priority": 0,
        "protocol": "string",
        "source_cidr_block": "string",
        "source_port_range": "string"
      }
    ]
  },
  "path": {
    "project_id": "value",
    "traffic_mirror_filter_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC BatchCreateTrafficMirrorFilterRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "request_id": "8dec5453-1690-4378-a976-40ba5e6d62ff",
  "traffic_mirror_filter_rules": [
    {
      "action": "accept",
      "created_at": "2023-03-22T07:07:55Z",
      "description": "",
      "direction": "ingress",
      "ethertype": "IPv4",
      "id": "1be5f64b-49a1-427d-a49e-9619cfb0492c",
      "priority": 29,
      "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
      "protocol": "ICMP",
      "source_cidr_block": "192.168.0.0/24",
      "traffic_mirror_filter_id": "417d7317-6c17-4428-a0f3-997d3e2293a0",
      "updated_at": "2023-03-22T07:07:55Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
