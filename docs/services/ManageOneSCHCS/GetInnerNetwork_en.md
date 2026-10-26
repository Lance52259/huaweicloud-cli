# GetInnerNetwork

Query details about an internal network based on a specified ID.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/networks/{{id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --id
    required    string    path    Indicates the network ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --vpc_id
    required    string    query    Indicates the VPC ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS GetInnerNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS GetInnerNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "vpc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS GetInnerNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_infra_id": "FC_cn-global-2_192.168.132.121",
  "create_time": "1548801834599",
  "description": "desc",
  "dvs_id": "1",
  "dvs_name": "ManagementDVS",
  "dvs_urn": "urn:sites:310C06F5:dvswitchs:1",
  "id": "e3145c7a-201c-45ff-b16d-4e3dc4d9501c",
  "ip_bcst_suppress": 0,
  "is_calc_tcp_check_sum": false,
  "is_dhcp_isolation": false,
  "is_ip_mac_bind": false,
  "name": "network_f5a6",
  "pg_urn": "urn:sites:310C06F5:dvswitchs:1:portgroups:104",
  "qos": {
    "accept_average_bandwidth": 4000,
    "accept_burst_size": 4000,
    "accept_max_bandwidth": 4000,
    "id": "e7a12b71-e8e9-4b73-9d25-8b90e3dfc9d4",
    "name": "qos-7cca_pj",
    "priority": 2,
    "send_average_bandwidth": 4000,
    "send_burst_size": 4000,
    "send_max_bandwidth": 4000
  },
  "type": "INTERNAL",
  "vlan_id": "1245",
  "vlan_range": null,
  "vpc_id": "e18505e3-ffe4-4fc4-8ad8-3bef2d27d4cd",
  "vsp_num": 0
}
```

## Common Error Codes

No built-in error code data for this service.
