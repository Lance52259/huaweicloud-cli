# ShowTrafficMirrorFilterRule

This API is used to querying details about a traffic mirror filter rule

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/traffic-mirror-filter-rules/{{traffic_mirror_filter_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --traffic_mirror_filter_rule_id
    required    string    path    traffic mirror filter rule ID
```

## Examples

```bash
hcloud VPC ShowTrafficMirrorFilterRule/v3 --cli-profile=profileName --project_id=value --traffic_mirror_filter_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  traffic_mirror_filter_rule.id
    string    Traffic mirror filter rule ID
  traffic_mirror_filter_rule.project_id
    string    Project ID
  traffic_mirror_filter_rule.description
    string    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filter_rule.traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_filter_rule.direction
    string    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  traffic_mirror_filter_rule.source_cidr_block
    string    Source CIDR block of the mirrored traffic
  traffic_mirror_filter_rule.destination_cidr_block
    string    Destination CIDR block of the mirrored traffic
  traffic_mirror_filter_rule.source_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter_rule.destination_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter_rule.ethertype
    string    IP address version of the mirrored traffic
    The value can be IPv4 or IPv6.
  traffic_mirror_filter_rule.protocol
    string    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  traffic_mirror_filter_rule.action
    string    Whether to accept or reject traffic
    The value can be accept or reject.
  traffic_mirror_filter_rule.priority
    integer    Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  traffic_mirror_filter_rule.created_at
    string    Time when a traffic mirror filter rule is created
  traffic_mirror_filter_rule.updated_at
    string    Time when a traffic mirror filter rule is updated
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "ca9682cf-0680-469f-bb04-5b0f17b075d0",
  "traffic_mirror_filter_rule": {
    "action": "accept",
    "created_at": "2023-02-23T16:08:45Z",
    "description": "123",
    "destination_cidr_block": "9.9.9.9/32",
    "destination_port_range": "10-65535",
    "direction": "ingress",
    "ethertype": "IPv4",
    "id": "2230d5a2-1868-4264-b917-0e06fa132898",
    "priority": 20,
    "project_id": "7365fcd452924e398ec4cc1fe39c0d12",
    "protocol": "TCP",
    "source_cidr_block": "8.8.8.8/32",
    "traffic_mirror_filter_id": "417d7317-6c17-4428-a0f3-997d3e2293a0",
    "updated_at": "2023-02-23T16:17:12Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
