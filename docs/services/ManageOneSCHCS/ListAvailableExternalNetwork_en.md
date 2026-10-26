# ListAvailableExternalNetwork

Query allocated external networks in a VDC.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/available-external-networks/allocation`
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
  --vdc_id
    required    string    query    Indicates the VDC ID.
  --id
    optional    string    query    Indicates a network ID.
  --limit
    optional    integer    query    Indicates the number of data records displayed on each page. The value must be a positive integer.
  --name
    optional    string    query    Indicates a network name.
  --start
    optional    integer    query    Indicates the start position of the query. The value must be a non-negative integer.
  --status
    optional    string    query    Indicates a network status. Network status can be ACTIVE or UNKNOWN.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListAvailableExternalNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAvailableExternalNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "id": "value",
    "limit": 1,
    "name": "value",
    "start": 1,
    "status": "value",
    "vdc_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListAvailableExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "networks": [
    {
      "cloud_infra_id": null,
      "create_time": null,
      "description": "",
      "dvs_name": "mgr_cluster2",
      "dvs_urn": "urn:sites:310C06F5:dvswitchs:4",
      "id": "dc042cdf-1c31-4133-a2ba-7ff095df576b",
      "ip_bcst_suppress": null,
      "is_calc_tcp_check_sum": false,
      "is_dhcp_isolation": false,
      "is_ip_mac_bind": false,
      "is_used": false,
      "name": "external_net_1507",
      "pg_urn": null,
      "priority": null,
      "rx_burst_size": null,
      "rx_limit": null,
      "rx_peak_limit": null,
      "status": "ACTIVE",
      "tx_burst_size": null,
      "tx_limit": null,
      "tx_peak_limit": null,
      "tx_reserve": null,
      "tx_weight": null,
      "vlan_id": 8,
      "vlan_range": null,
      "vpc_id": null,
      "vsp_num": null
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
