# QueryNetwork

Query the network list in a specified project based on query criteria.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `POST /rest/orchestration/v3.0/fcvpc/networks/query-network`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    body    Indicates the cloud resource pool ID.
  --dvs_urns.[N]
    optional    array<string>    body    Indicates the DVS URN list, which can be used for querying the network list. The maximum number of DVS URN list in one query is 100.
  --id
    optional    string    body    Indicates the network ID, which is used for fuzzy search. This parameter is optional.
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
  --ipv4_subnet.subnet_id
    optional    string    body    Indicates the subnet ID.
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
  --ipv6_subnet.subnet_id
    optional    string    body    Indicates the subnet ID.
  --limit
    optional    string    body    Indicates the number of data records displayed on each page. The maximum value is 100. This parameter is optional.
  --name
    optional    string    body    Indicates the network name, which is used for fuzzy search. This parameter is optional.
  --order
    optional    string    body    Indicates the sorting field. The value can be create_time (default) or name. This parameter is optional.
  --order_type
    optional    string    body    Indicates the sorting order. The value can be asc (ascending order) or desc (descending order). The default value is desc. This parameter is optional.
  --pg_urns.[N]
    optional    array<string>    body    Indicates the list of the internal network URNs, which can be used for querying the network list. You can query a maximum of 100 internal network URNs. This parameter is optional.
  --start
    optional    string    body    Indicates the start page number of the pagination query. The value must be a non-negative integer. This parameter is optional.
  --status
    optional    string    body    Indicates the network status. The value can be ACTIVE, UNKNOWN.
  --type
    optional    string    body    Indicates the network type. The value can be INTERNAL or EXTERNAL. When you query networks on ManageOne Operation Management Portal, the value must be EXTERNAL. When you query external networks on ManageOne Tenant Portal, the vdc_id parameter must be set.
  --vdc_id
    optional    string    body    Indicates the VDC ID. When this parameter is set, the value of the type parameter must be EXTERNAL.
  --vpc_id
    optional    string    body    Indicates the VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS QueryNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "cloud_infra_id": "value",
    "dvs_urns": [
      {}
    ],
    "id": "value",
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
      "ip_allocation_policy": 1,
      "subnet_id": "value"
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
      "ip_allocation_policy": 1,
      "subnet_id": "value"
    },
    "limit": "value",
    "name": "value",
    "order": "value",
    "order_type": "value",
    "pg_urns": [
      {}
    ],
    "start": "value",
    "status": "value",
    "type": "value",
    "vdc_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS QueryNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networks": [
    {
      "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
      "create_time": "1548724046413",
      "description": "29hao",
      "dvs_id": "1",
      "dvs_name": "ManagementDVS",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
      "id": "4c267bbd-5be6-4905-a03c-de9990dcbe02",
      "ip_bcst_suppress": 0,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "name": "abc123",
      "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:94",
      "qos": null,
      "type": "INTERNAL",
      "vlan_id": "0",
      "vlan_range": null,
      "vpc_id": "bb1a824a-79a8-467d-a3b5-99b767c8cc35",
      "vsp_num": 0
    },
    {
      "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
      "create_time": "1548724105880",
      "description": "29hao",
      "dvs_id": "1",
      "dvs_name": "ManagementDVS",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
      "id": "8bb0fd8e-edb6-4e80-9418-a0617d4f761b",
      "ip_bcst_suppress": 0,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "name": "abc123",
      "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:95",
      "qos": null,
      "type": "INTERNAL",
      "vlan_id": "0",
      "vlan_range": null,
      "vpc_id": "bb1a824a-79a8-467d-a3b5-99b767c8cc35",
      "vsp_num": 0
    }
  ],
  "total": 2
}
```

## Common Error Codes

No built-in error code data for this service.
