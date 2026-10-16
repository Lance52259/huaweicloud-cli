# NeutronCreateFirewallRule

This API is used to create a network ACL rule. 

- Service: VPC (VPC)
- API Version: v2
- Request: `POST /v2.0/fwaas/firewall_rules`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --firewall_rule.action
    optional    string    body    Action performed on traffic passing through the network ACL.
    The value can be DENY or ALLOW.
  --firewall_rule.description
    optional    string    body    Network ACL rule description.
    The value can contain no more than 255 characters.
  --firewall_rule.destination_ip_address
    optional    string    body    Destination IP address or CIDR block.
  --firewall_rule.destination_port
    optional    string    body    Destination port or port range.
  --firewall_rule.enabled
    optional    boolean    body    Whether to enable the network ACL rule.
  --firewall_rule.ip_version
    optional    integer    body    IP protocol version
  --firewall_rule.name
    optional    string    body    Network ACL rule name.
    The value can contain no more than 255 characters.
  --firewall_rule.protocol
    optional    string    body    IP protocol
     The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  --firewall_rule.source_ip_address
    optional    string    body    Source IP address or CIDR block.
  --firewall_rule.source_port
    optional    string    body    Source port or port range.
```

## Examples

1. Run `hcloud VPC NeutronCreateFirewallRule/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronCreateFirewallRule/v2 --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "firewall_rule": {
      "action": "value",
      "description": "value",
      "destination_ip_address": "value",
      "destination_port": "value",
      "enabled": true,
      "ip_version": 1,
      "name": "value",
      "protocol": "value",
      "source_ip_address": "value",
      "source_port": "value"
    }
  }
}
```

```bash
hcloud VPC NeutronCreateFirewallRule/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 201) fields:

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

### Successful response example (HTTP 201)

```json
{
  "firewall_rule": {
    "action": "allow",
    "description": "",
    "destination_ip_address": null,
    "destination_port": "80",
    "enabled": true,
    "id": "b94acf06-efc2-485d-ba67-a61acf2a7e28",
    "ip_version": 4,
    "name": "ALLOW_HTTP",
    "protocol": "tcp",
    "public": false,
    "source_ip_address": null,
    "source_port": null,
    "tenant_id": "23c8a121505047b6869edf39f3062712"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
