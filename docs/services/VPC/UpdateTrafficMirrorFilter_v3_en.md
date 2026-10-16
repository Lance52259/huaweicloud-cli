# UpdateTrafficMirrorFilter

This API is used to update a traffic mirror filter

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/vpc/traffic-mirror-filters/{{traffic_mirror_filter_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --traffic_mirror_filter_id
    required    string    path    traffic mirror filter ID
  --traffic_mirror_filter.description
    optional    string    body    Description of a traffic mirror filter
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --traffic_mirror_filter.name
    optional    string    body    Traffic mirror filter name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
```

## Examples

```bash
hcloud VPC UpdateTrafficMirrorFilter/v3 --cli-profile=profileName --project_id=value --traffic_mirror_filter_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  traffic_mirror_filter.id
    string    Traffic mirror filter ID
  traffic_mirror_filter.project_id
    string    Project ID
  traffic_mirror_filter.description
    string    Description of a traffic mirror filter
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filter.name
    string    Traffic mirror filter name
    The value can contain 1 to 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  traffic_mirror_filter.ingress_rules.[N].id
    string    Traffic mirror filter rule ID
  traffic_mirror_filter.ingress_rules.[N].project_id
    string    Project ID
  traffic_mirror_filter.ingress_rules.[N].description
    string    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filter.ingress_rules.[N].traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_filter.ingress_rules.[N].direction
    string    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  traffic_mirror_filter.ingress_rules.[N].source_cidr_block
    string    Source CIDR block of the mirrored traffic
  traffic_mirror_filter.ingress_rules.[N].destination_cidr_block
    string    Destination CIDR block of the mirrored traffic
  traffic_mirror_filter.ingress_rules.[N].source_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter.ingress_rules.[N].destination_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter.ingress_rules.[N].ethertype
    string    IP address version of the mirrored traffic
    The value can be IPv4 or IPv6.
  traffic_mirror_filter.ingress_rules.[N].protocol
    string    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  traffic_mirror_filter.ingress_rules.[N].action
    string    Whether to accept or reject traffic
    The value can be accept or reject.
  traffic_mirror_filter.ingress_rules.[N].priority
    integer    Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  traffic_mirror_filter.ingress_rules.[N].created_at
    string    Time when a traffic mirror filter rule is created
  traffic_mirror_filter.ingress_rules.[N].updated_at
    string    Time when a traffic mirror filter rule is updated
  traffic_mirror_filter.egress_rules.[N].id
    string    Traffic mirror filter rule ID
  traffic_mirror_filter.egress_rules.[N].project_id
    string    Project ID
  traffic_mirror_filter.egress_rules.[N].description
    string    Description of a traffic mirror filter rule
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  traffic_mirror_filter.egress_rules.[N].traffic_mirror_filter_id
    string    Traffic mirror filter ID
  traffic_mirror_filter.egress_rules.[N].direction
    string    Traffic direction
    The value can be ingress (inbound direction) or egress (outbound direction).
  traffic_mirror_filter.egress_rules.[N].source_cidr_block
    string    Source CIDR block of the mirrored traffic
  traffic_mirror_filter.egress_rules.[N].destination_cidr_block
    string    Destination CIDR block of the mirrored traffic
  traffic_mirror_filter.egress_rules.[N].source_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter.egress_rules.[N].destination_port_range
    string    Source port range
    Value range: 1-65535
    Format: 80-200
  traffic_mirror_filter.egress_rules.[N].ethertype
    string    IP address version of the mirrored traffic
    The value can be IPv4 or IPv6.
  traffic_mirror_filter.egress_rules.[N].protocol
    string    Protocol of the mirrored traffic
    The value can be TCP, UDP, ICMP, ICMPV6, or ALL.
  traffic_mirror_filter.egress_rules.[N].action
    string    Whether to accept or reject traffic
    The value can be accept or reject.
  traffic_mirror_filter.egress_rules.[N].priority
    integer    Mirror filter rule priority
    Value range: 1-65535. A smaller value indicates a higher priority.
  traffic_mirror_filter.egress_rules.[N].created_at
    string    Time when a traffic mirror filter rule is created
  traffic_mirror_filter.egress_rules.[N].updated_at
    string    Time when a traffic mirror filter rule is updated
  traffic_mirror_filter.created_at
    string    Time when a traffic mirror filter is created
  traffic_mirror_filter.updated_at
    string    Time when a traffic mirror filter is updated
  traffic_mirror_filter.type
    string    Definition:
      Mirror source type of a traffic mirror filter.
    Range:
      eni: elastic network interface
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "f05abcd9-fa75-43a5-a795-b3d8e8b7a9e9",
  "traffic_mirror_filter": {
    "created_at": "2022-08-29T06:22:01Z",
    "description": "description",
    "egress_rules": [],
    "id": "59d2b2e7-0d35-41f7-a12e-f7699366cd21",
    "ingress_rules": [],
    "name": "test1",
    "project_id": "49a42f378df747bf8b8f6a70e25b63fb",
    "updated_at": "2022-08-29T06:22:01Z"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
