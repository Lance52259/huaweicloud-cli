# CreateNetwork

Create an inner network in a VPC.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --region
    required    string    header    Indicates a region.
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --dvs_urn
    required    string    body    Indicates the URN of the associated DVS.
  --name
    required    string    body    Indicates the network name. The value can contain 1 to 64 characters. Only Chinese characters, letters, digits, hyphens (-), and underscores (_) are allowed.
  --vlan
    required    integer    body    Indicates the VLAN ID.
  --vpc_id
    required    string    body    Indicates the VPC ID.
  --description
    optional    string    body    Indicates the network description. The value can contain 0 to 1024 characters. Angle brackets (<>) are not allowed.
  --ipv4_primary_dns
    optional    string    body    Indicates the IPv4 address of the preferred DNS server.
  --ipv4_second_dns
    optional    string    body    Indicates the IPv4 address of the alternate DNS server.
  --ipv4_subnet.allocation_pools.[N].end
    optional    string    body    Indicates the end IP address.
  --ipv4_subnet.allocation_pools.[N].start
    optional    string    body    Indicates the start IP address.
  --ipv4_subnet.cidr
    optional    string    body    Indicates the subnet or mask.
  --ipv4_subnet.gateway_ip
    optional    string    body    Indicates the gateway.
  --ipv4_subnet.ip_allocation_policy
    optional    integer    body    Indicates the IP address assignment mode. Value 1 indicates the static injection mode. Value 2 indicates the manual mode.
  --ipv6_primary_dns
    optional    string    body    Indicates the IPv6 address of the preferred DNS server.
  --ipv6_second_dns
    optional    string    body    Indicates the IPv6 address of the alternate DNS server.
  --ipv6_subnet.allocation_pools.[N].end
    optional    string    body    Indicates the end IP address.
  --ipv6_subnet.allocation_pools.[N].start
    optional    string    body    Indicates the start IP address.
  --ipv6_subnet.cidr
    optional    string    body    Indicates the subnet or mask.
  --ipv6_subnet.gateway_ip
    optional    string    body    Indicates the gateway.
  --ipv6_subnet.ip_allocation_policy
    optional    integer    body    Indicates the IP address assignment mode. Value 1 indicates the static injection mode. Value 2 indicates the manual mode.
  --qos_id
    optional    string    body    Indicates the ID of an associated QoS.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS CreateNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS CreateNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "description": "value",
    "dvs_urn": "value",
    "ipv4_primary_dns": "value",
    "ipv4_second_dns": "value",
    "ipv4_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ],
      "cidr": "value",
      "gateway_ip": "value",
      "ip_allocation_policy": 1
    },
    "ipv6_primary_dns": "value",
    "ipv6_second_dns": "value",
    "ipv6_subnet": {
      "allocation_pools": [
        {
          "end": "value",
          "start": "value"
        }
      ],
      "cidr": "value",
      "gateway_ip": "value",
      "ip_allocation_policy": 1
    },
    "name": "value",
    "qos_id": "value",
    "vlan": 1,
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS CreateNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "uri": "30000000223",
  "urn": "5e36b994-fa91-4ae8-b177-483074c04b35"
}
```

## Common Error Codes

No built-in error code data for this service.
