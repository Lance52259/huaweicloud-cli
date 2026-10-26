# NeutronListFirewallRules

This API is used to query all network ACL rules accessible to the tenant submitting the request. A maximum of 2000 records can be returned for each query. If the number of records exceeds 2000, the pagination marker will be returned. 

- Service: VPC (VPC)
- API Version: v2
- Request: `GET /v2.0/fwaas/firewall_rules`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --action
    optional    string    query    Filter network ACL rules by action.
  --description
    optional    array<string>    query    Filter network ACL rules by description.
  --id
    optional    array<string>    query    Filter network ACL rules by ID.
  --limit
    optional    integer    query    Number of records on each page.
  --marker
    optional    string    query    Start resource ID of pagination query. If the parameter is left blank, only resources on the first page are queried.
  --name
    optional    array<string>    query    Filter network ACL rules by name.
  --tenant_id
    optional    string    query    Filter network ACL rules by tenant ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud VPC NeutronListFirewallRules/v2 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud VPC NeutronListFirewallRules/v2 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "action": "value",
    "description": [
      "value1"
    ],
    "id": [
      "value1"
    ],
    "limit": 1,
    "marker": "value",
    "name": [
      "value1"
    ],
    "tenant_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud VPC NeutronListFirewallRules/v2 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  firewall_rules.[N].id
    string    Network ACL rule UUID.
  firewall_rules.[N].name
    string    Network ACL rule name.
    The value can contain no more than 255 characters.
  firewall_rules.[N].description
    string    Network ACL rule description.
    The value can contain no more than 255 characters.
  firewall_rules.[N].action
    string    Action performed on traffic passing through the network ACL.
    The value can be DENY or ALLOW.
  firewall_rules.[N].protocol
    string    IP protocol
     The value can be TCP, UDP, ICMP, ICMPV6, or an IP protocol number (0–255).
  firewall_rules.[N].ip_version
    integer    IP protocol version
    The value can be IPv4 or IPv6.
  firewall_rules.[N].enabled
    boolean    Whether to enable the network ACL rule.
    The value can be true or false.
  firewall_rules.[N].public
    boolean    Whether the network ACL rule can be shared by different tenants.
    The value can be true or false.
  firewall_rules.[N].destination_ip_address
    string    Destination IP address or CIDR block.
  firewall_rules.[N].destination_port
    string    Destination port or port range.
  firewall_rules.[N].source_ip_address
    string    Source IP address or CIDR block.
  firewall_rules.[N].source_port
    string    Source port or port range.
  firewall_rules.[N].tenant_id
    string    Project ID.
  firewall_rules.[N].project_id
    string    Project ID.
  firewall_rules_links.[N].href
    string    API link
  firewall_rules_links.[N].rel
    string    Relationship between the API link and the API version.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "firewall_rules": [
    {
      "action": "deny",
      "description": "",
      "destination_ip_address": null,
      "destination_port": null,
      "enabled": true,
      "firewall_policy_id": "b4f81251-c47a-4fe1-8579-6f9271d015d1",
      "id": "2a193015-4a88-4aa1-84ad-d4955adae707",
      "ip_version": 4,
      "mode": "normal",
      "name": "crhfwruleupdate",
      "position": 1,
      "project_id": "f480f5d250824e5fafedcf05acf1419c",
      "protocol": "tcp",
      "rule_profile": "",
      "shared": false,
      "source_ip_address": null,
      "source_port": null,
      "tenant_id": "f480f5d250824e5fafedcf05acf1419c"
    },
    {
      "action": "deny",
      "description": "update check parameter",
      "destination_ip_address": null,
      "destination_port": "40:60",
      "enabled": false,
      "firewall_policy_id": null,
      "id": "db7a204c-9eb1-40a2-9bd6-ed5cfd3cff32",
      "ip_version": 4,
      "mode": "mix",
      "name": "update_firewall-role-tommy",
      "position": null,
      "protocol": "tcp",
      "rule_profile": "",
      "shared": true,
      "source_ip_address": null,
      "source_port": "20:50",
      "tenant_id": "a1c6f90c94334bd2953d9a61b8031a68"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
