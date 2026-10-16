# NeutronShowFirewallRule

This API is used to query a specific network ACL rule. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/fwaas/firewall_rules/{{firewall_rule_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --firewall_rule_id
    required    string    path    Network ACL rule ID
```

## Examples

```bash
hcloud VPC NeutronShowFirewallRule/v2 --cli-profile=profileName --firewall_rule_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  firewall_rule.id
    string    Network ACL rule UUID.
  firewall_rule.name
    string    Network ACL rule name.
    The value can contain no more than 255 characters.
  firewall_rule.description
    string    Network ACL rule description.
    The value can contain no more than 255 characters.
  firewall_rule.action
    string    Action performed on traffic passing through the network ACL.
    The value can be DENY or ALLOW.
  firewall_rule.protocol
    string    IP protocol
     The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  firewall_rule.ip_version
    integer    IP protocol version
    The value can be IPv4 or IPv6.
  firewall_rule.enabled
    boolean    Whether to enable the network ACL rule.
    The value can be true or false.
  firewall_rule.public
    boolean    Whether the network ACL rule can be shared by different tenants.
    The value can be true or false.
  firewall_rule.destination_ip_address
    string    Destination IP address or CIDR block.
  firewall_rule.destination_port
    string    Destination port or port range.
  firewall_rule.source_ip_address
    string    Source IP address or CIDR block.
  firewall_rule.source_port
    string    Source port or port range.
  firewall_rule.tenant_id
    string    Project ID.
  firewall_rule.project_id
    string    Project ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_rule": {
    "action": "allow",
    "description": "",
    "destination_ip_address": null,
    "destination_port": null,
    "enabled": true,
    "firewall_policy_id": null,
    "id": "514e6776-162a-4b5d-ab8b-aa36b86655ef",
    "ip_version": 4,
    "mode": "normal",
    "name": "bobby_rule",
    "position": null,
    "protocol": "tcp",
    "rule_profile": "",
    "shared": false,
    "source_ip_address": null,
    "source_port": null,
    "tenant_id": "4490a89232ce46d4ae4bfb227ef1a40a"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
