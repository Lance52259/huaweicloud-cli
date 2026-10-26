# ListInnerNetworks

Query the list of Inner Network for VPCs in a specified project at the tenant side.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/networks`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --vpc_id
    required    string    query    Indicates the VPC ID.
  --id
    optional    string    query    Indicates the network ID, which is used for fuzzy search. This parameter is optional.
  --limit
    optional    string    query    Indicates the number of data records displayed on each page. The maximum value is 100. This parameter is optional.
  --name
    optional    string    query    Indicates the network name, which is used for fuzzy search. This parameter is optional.
  --order
    optional    string    query    Indicates the sorting field. The value can be create_time (default) or name. This parameter is optional.
  --order_type
    optional    string    query    Indicates the sorting order. The value can be asc (ascending order) or desc (descending order). The default value is desc. This parameter is optional.
  --start
    optional    string    query    Indicates the start page number of the pagination query. The value must be a non-negative integer. This parameter is optional.
  --status
    optional    string    query    Indicates the network status. The value can be ACTIVE, UNKNOWN.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListInnerNetworks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListInnerNetworks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": "value",
    "name": "value",
    "order": "value",
    "order_type": "value",
    "start": "value",
    "status": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListInnerNetworks --cli-profile=profileName --cli-jsonInput=request.json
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
