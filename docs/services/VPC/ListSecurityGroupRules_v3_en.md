# ListSecurityGroupRules

This API is used to query security group rules.

- Service: VPC (VPC)
- API Version: v3
- Request: `GET /v3/{{project_id}}/vpc/security-group-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --action
    optional    string    query    Action of the security group rule.
    Value range: allow, deny.
  --description
    optional    array<string>    query    Provides supplementary information about the security group. This field can be used to precisely filter security groups. Multiple descriptions can be specified for filtering.
  --direction
    optional    string    query    Access control direction specified in the security group rule.
  --enabled
    optional    boolean    query    Whether to enable a security group rule. Only one value can be specified for filtering.
    Value range: true, false.
  --ethertype
    optional    array<string>    query    IP protocol version.
    Value range: IPv4, IPv6, ipv4, ipv6.
  --id
    optional    array<string>    query    ID of the security group rule. Multiple IDs can be specified for filtering.
  --limit
    optional    integer    query    Number of records displayed on each page.
    Value range: 0 to 2000.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --priority
    optional    array<integer>    query    Rule priority in a security group. Multiple priorities can be specified for filtering.
  --protocol
    optional    array<string>    query    Protocol specified in the security group rule. Multiple protocols can be specified for filtering.
  --remote_address_group_id
    optional    array<string>    query    ID of the remote IP address group. Multiple IDs can be specified for filtering.
  --remote_group_id
    optional    array<string>    query    ID of the remote security group. Multiple IDs can be specified for filtering.
  --remote_ip_prefix
    optional    string    query    Remote IP address.
    The value is a CIDR block.
  --security_group_id
    optional    array<string>    query    ID of the security group to which the security group rule belongs. Multiple IDs can be specified for filtering.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC ListSecurityGroupRules/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC ListSecurityGroupRules/v3 --skeleton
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
    "description": [
      "value1"
    ],
    "direction": "value",
    "enabled": true,
    "ethertype": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "priority": [
      "value1"
    ],
    "protocol": [
      "value1"
    ],
    "remote_address_group_id": [
      "value1"
    ],
    "remote_group_id": [
      "value1"
    ],
    "remote_ip_prefix": "value",
    "security_group_id": [
      "value1"
    ]
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC ListSecurityGroupRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  request_id
    string    Request ID
  security_group_rules.[N].id
    string    Security group rule ID, which uniquely identifies the security group rule.
    The value is in UUID format with hyphens (-).
  security_group_rules.[N].description
    string    Provides supplementary information about the security group.
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  security_group_rules.[N].security_group_id
    string    ID of the security group to which the security group rule belongs.
  security_group_rules.[N].direction
    string    Inbound or outbound direction of a security group rule.
    The value can be ingress (inbound direction) or egress (outbound direction).
  security_group_rules.[N].protocol
    string    Protocol type.
    The value can be icmp, tcp, udp, icmpv6 or an IP protocol number.
    If the parameter is left blank, all protocols are supported. When the protocol is icmpv6, IP version should be IPv6. When the protocol is icmp, IP version should be IPv4.
  security_group_rules.[N].ethertype
    string    IP protocol version.
    The value can be IPv4 or IPv6.
    If you do not set this parameter, IPv4 is used by default.
  security_group_rules.[N].multiport
    string    Port or port range.
    The value can be a single port (80), a port range (1-30), or inconsecutive ports separated by commas (22,3389,80).
  security_group_rules.[N].action
    string    Action of the security group rule.
    The value can be allow or deny.
    The default value is deny.
  security_group_rules.[N].priority
    integer    Rule priority.
    The value is from 1 to 100. The value 1 indicates the highest priority.
  security_group_rules.[N].remote_group_id
    string    ID of the remote security group.
    Value range: ID of an existing security group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_address_group_id.
  security_group_rules.[N].remote_ip_prefix
    string    Remote IP address. If direction is set to egress, the parameter specifies the source IP address. If direction is set to ingress, the parameter specifies the destination IP address.
    The value is an IP address or a CIDR block.
    The parameter is exclusive with parameters remote_group_id and remote_address_group_id.
  security_group_rules.[N].remote_address_group_id
    string    ID of the remote IP address group.
    Value range: ID of an existing IP address group.
    The parameter is exclusive with parameters remote_ip_prefix and remote_group_id.
  security_group_rules.[N].created_at
    string    Time when the security group rule is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group_rules.[N].updated_at
    string    Time when the security group rule is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  security_group_rules.[N].project_id
    string    ID of the project to which the security group rule belongs.
  security_group_rules.[N].enabled
    boolean    Whether to enable a security group rule.
    Value range: true or false.
    Default value: true.
  page_info.previous_marker
    string    First record on the current page
  page_info.current_count
    integer    Total number of records on the current page
  page_info.next_marker
    string    Last record on the current page. This parameter does not exist if the page is the last one.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "request_id": "80747d36e3376c0894ba8f9a9156355d",
  "security_group_rules": [
    {
      "action": "allow",
      "created_at": "2020-08-13T07:12:36Z",
      "description": "security group rule description",
      "direction": "ingress",
      "enabled": true,
      "ethertype": "IPv4",
      "id": "f626eb24-d8bd-4d26-ae0b-c16bb65730cb",
      "multiport": "333",
      "priority": 1,
      "project_id": "060576782980d5762f9ec014dd2f1148",
      "protocol": "tcp",
      "remote_address_group_id": null,
      "remote_group_id": null,
      "remote_ip_prefix": "10.10.0.0/16",
      "security_group_id": "0552091e-b83a-49dd-88a7-4a5c86fd9ec3",
      "updated_at": "2020-08-13T07:12:36Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
