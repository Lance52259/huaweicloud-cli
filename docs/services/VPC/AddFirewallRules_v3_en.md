# AddFirewallRules

Adding Rules to a Network ACL

- Service: VPC (VPC)
- API Version: v3
- Request: `PUT /v3/{{project_id}}/vpc/firewalls/{{firewall_id}}/insert-rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --firewall_id
    required    string    path    Unique ID of a Network ACL
  --dry_run
    optional    boolean    body    Whether to only check the request.
    Value range:
    -true: A check request will be sent and the network ACL rule will not be added. Check items include mandatory parameters, request format, and constraints. If the check fails, the system returns an error. If the check succeeds, response code 202 will be returned.
    -false (default value): A request will be sent and a network ACL rule will be added.
  --firewall.egress_rules.[N].action
    optional    string    body    Actions performed by ACL rules on traffic.
    The value can be allow, deny.
  --firewall.egress_rules.[N].description
    optional    string    body    Network ACL description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --firewall.egress_rules.[N].destination_address_group_id
    optional    string    body    The ID of destination address group of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  --firewall.egress_rules.[N].destination_ip_address
    optional    string    body    Destination IP address or CIDR block of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  --firewall.egress_rules.[N].destination_port
    optional    string    body    Destination port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  --firewall.egress_rules.[N].enabled
    optional    boolean    body    Whether to enable the ACL rule.
    The value can be true (enabled) or false (disabled).
    The default value is true.
  --firewall.egress_rules.[N].ip_version
    optional    integer    body    IP protocol version of an ACL rule.
    The value can be IPv4 or IPv6.
  --firewall.egress_rules.[N].name
    optional    string    body    Network ACL name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --firewall.egress_rules.[N].protocol
    optional    string    body    The protocal of an ACL rule.
    The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  --firewall.egress_rules.[N].source_address_group_id
    optional    string    body    The ID of source address group of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  --firewall.egress_rules.[N].source_ip_address
    optional    string    body    Source IP address or CIDR block of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  --firewall.egress_rules.[N].source_port
    optional    string    body    Source port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  --firewall.ingress_rules.[N].action
    optional    string    body    Actions performed by ACL rules on traffic.
    The value can be allow, deny.
  --firewall.ingress_rules.[N].description
    optional    string    body    Network ACL description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  --firewall.ingress_rules.[N].destination_address_group_id
    optional    string    body    The ID of destination address group of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  --firewall.ingress_rules.[N].destination_ip_address
    optional    string    body    Destination IP address or CIDR block of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  --firewall.ingress_rules.[N].destination_port
    optional    string    body    Destination port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  --firewall.ingress_rules.[N].enabled
    optional    boolean    body    Whether to enable the ACL rule.
    The value can be true (enabled) or false (disabled).
    The default value is true.
  --firewall.ingress_rules.[N].ip_version
    optional    integer    body    IP protocol version of an ACL rule.
    The value can be IPv4 or IPv6.
  --firewall.ingress_rules.[N].name
    optional    string    body    Network ACL name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  --firewall.ingress_rules.[N].protocol
    optional    string    body    The protocal of an ACL rule.
    The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  --firewall.ingress_rules.[N].source_address_group_id
    optional    string    body    The ID of source address group of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  --firewall.ingress_rules.[N].source_ip_address
    optional    string    body    Source IP address or CIDR block of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  --firewall.ingress_rules.[N].source_port
    optional    string    body    Source port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  --firewall.insert_after_rule
    optional    string    body    The ACL rule to be inserted is placed after a specified rule of ingress rules or egress rules. 
    If this parameter is not specified, the ACL rule is inserted at the beginning of the list of the ingress rules or egress rules.
    If insert_after_rule is specified, only one of ingress_rules and egress_rules can be set at the same time, and the rule exists in the ingress rules or egress rules.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC AddFirewallRules/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC AddFirewallRules/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "dry_run": true,
    "firewall": {
      "egress_rules": [
        {
          "action": "string",
          "description": "string",
          "destination_address_group_id": "string",
          "destination_ip_address": "string",
          "destination_port": "string",
          "enabled": true,
          "ip_version": 0,
          "name": "string",
          "protocol": "string",
          "source_address_group_id": "string",
          "source_ip_address": "string",
          "source_port": "string"
        }
      ],
      "ingress_rules": [
        {
          "action": "string",
          "description": "string",
          "destination_address_group_id": "string",
          "destination_ip_address": "string",
          "destination_port": "string",
          "enabled": true,
          "ip_version": 0,
          "name": "string",
          "protocol": "string",
          "source_address_group_id": "string",
          "source_ip_address": "string",
          "source_port": "string"
        }
      ],
      "insert_after_rule": "string"
    }
  },
  "path": {
    "firewall_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC AddFirewallRules/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewall.id
    string    Unique ID of a Network ACL
    The value must be in standard UUID format.
  firewall.name
    string    Network ACL name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.description
    string    Network ACL description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.project_id
    string    Project ID
  firewall.created_at
    string    Time (UTC) when the ACL is created.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  firewall.updated_at
    string    Time (UTC) when the ACL is updated.
    UTC time in the format of yyyy-MM-ddTHH:mmss
  firewall.admin_state_up
    boolean    Whether to enable the ACL. 
    The value can be true (enabled) or false (disabled). The default value is true.
  firewall.status
    string    The Status of the ACL.
  firewall.enterprise_project_id
    string    ID of the enterprise project to which the ACL belongs.
    The value is 0 or a string that contains a maximum of 36 characters in UUID format with hyphens (-). Value 0 indicates the default enterprise project.
  firewall.tags.[N].key
    string    Tag key.
    The key of the same resource must be unique.
  firewall.tags.[N].value
    string    Tag value
  firewall.associations.[N].virsubnet_id
    string    ID of the subnet associated to the ACL.
  firewall.ingress_rules.[N].id
    string    Unique ID of an ACL rule
    The value must be in standard UUID format.
  firewall.ingress_rules.[N].name
    string    ACL rule name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.ingress_rules.[N].description
    string    ACL rule description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.ingress_rules.[N].action
    string    Actions performed by ACL rules on traffic.
    The value can be allow, deny.
  firewall.ingress_rules.[N].protocol
    string    The protocal of an ACL rule.
    The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  firewall.ingress_rules.[N].ip_version
    integer    IP protocol version of an ACL rule.
    The value can be IPv4 or IPv6.
  firewall.ingress_rules.[N].source_ip_address
    string    Source IP address or CIDR block of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  firewall.ingress_rules.[N].destination_ip_address
    string    Destination IP address or CIDR block of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  firewall.ingress_rules.[N].source_port
    string    Source port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  firewall.ingress_rules.[N].destination_port
    string    Destination port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  firewall.ingress_rules.[N].source_address_group_id
    string    The ID of source address group of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  firewall.ingress_rules.[N].destination_address_group_id
    string    The ID of destination address group of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  firewall.ingress_rules.[N].enabled
    boolean    Whether to enable the ACL rule.
    The value can be true (enabled) or false (disabled).
    The default value is true.
  firewall.egress_rules.[N].id
    string    Unique ID of an ACL rule
    The value must be in standard UUID format.
  firewall.egress_rules.[N].name
    string    ACL rule name
    The value can contain no more than 64 characters, including letters, digits, underscores (_), hyphens (-), and periods (.).
  firewall.egress_rules.[N].description
    string    ACL rule description
    The value can contain no more than 255 characters and cannot contain angle brackets (< or >).
  firewall.egress_rules.[N].action
    string    Actions performed by ACL rules on traffic.
    The value can be allow, deny.
  firewall.egress_rules.[N].protocol
    string    The protocal of an ACL rule.
    The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  firewall.egress_rules.[N].ip_version
    integer    IP protocol version of an ACL rule.
    The value can be IPv4 or IPv6.
  firewall.egress_rules.[N].source_ip_address
    string    Source IP address or CIDR block of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  firewall.egress_rules.[N].destination_ip_address
    string    Destination IP address or CIDR block of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  firewall.egress_rules.[N].source_port
    string    Source port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  firewall.egress_rules.[N].destination_port
    string    Destination port or port range of an ACL rule.
    Separated by commas(,).
    The default number of port groups is 20.
  firewall.egress_rules.[N].source_address_group_id
    string    The ID of source address group of an ACL rule,
    source_ip_address and source_address_group_id cannot be set at the same time.
  firewall.egress_rules.[N].destination_address_group_id
    string    The ID of destination address group of an ACL rule,
    destination_ip_address and destination_address_group_id cannot be set at the same time.
  firewall.egress_rules.[N].enabled
    boolean    Whether to enable the ACL rule.
    The value can be true (enabled) or false (disabled).
    The default value is true.
  firewall.type
    string    Definition:
      Type of the subnet that can be associated with a network ACL.
    Range:
      normal: The network ACL can be associated with common subnets. This is the default value.
      clouddcn: The network ACL can be associated with CloudDCN subnets.
  request_id
    string    Request ID
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall": {
    "admin_state_up": true,
    "associations": [
      {
        "virsubnet_id": "8359e5b0-353f-4ef3-a071-98e67a34a143"
      }
    ],
    "created_at": "2022-04-07T07:30:46",
    "description": "network_acl_test1",
    "egress_rules": [
      {
        "action": "allow",
        "description": "network_acl_rule test",
        "destination_address_group_id": null,
        "destination_ip_address": "192.168.6.0/24",
        "destination_port": "40-60,70-90",
        "enabled": true,
        "id": "f9a7731d-5bd9-4250-a524-b9a076fd5629",
        "ip_version": "4",
        "name": "network_acl_rule test",
        "protocol": "tcp",
        "source_address_group_id": null,
        "source_ip_address": "192.168.3.0/24",
        "source_port": "30-40,60-90"
      }
    ],
    "enterprise_project_id": "158ad39a-dab7-45a3-9b5a-2836b3cf93f9",
    "id": "e9a7731d-5bd9-4250-a524-b9a076fd5629",
    "ingress_rules": [
      {
        "action": "allow",
        "description": "network_acl_rule test",
        "destination_address_group_id": null,
        "destination_ip_address": "192.168.6.0/24",
        "destination_port": "40-60,70-90",
        "enabled": true,
        "id": "e9a7731d-5bd9-4250-a524-b9a076fd5629",
        "ip_version": "4",
        "name": "network_acl_rule test",
        "protocol": "tcp",
        "source_address_group_id": null,
        "source_ip_address": "192.168.3.0/24",
        "source_port": "30-40,60-90"
      }
    ],
    "name": "network_acl_test1",
    "project_id": "9476ea5a8a9849c38358e43c0c3a9e12",
    "status": "ACTIVE",
    "tags": [],
    "updated_at": "2022-04-07T07:30:46"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
