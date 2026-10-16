# ListAvailableExternalNetwork

Query allocated external networks in a VDC.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/available-external-networks/allocation`
- Global service

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud ManageOneSCHCS ListAvailableExternalNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListAvailableExternalNetwork --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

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

```bash
hcloud ManageOneSCHCS ListAvailableExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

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
