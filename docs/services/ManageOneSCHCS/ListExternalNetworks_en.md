# ListExternalNetworks

Query the external network list.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/external-networks`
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
  --dvs_urn
    optional    string    query    Indicates the DVS URN.
  --limit
    optional    string    query    Indicates the number of data records displayed on each page. The value must be a positive integer. If the start parameter is set, the limit parameter must be set.
  --name
    optional    string    query    Indicates the external network name, which is used for fuzzy search.
  --start
    optional    string    query    Indicates the start position of the query. The value must be a non-negative integer. If the limit parameter is set, the start parameter must be set.
  --status
    optional    string    query    Indicates the network status. The value can be ACTIVE, UNKNOWN.
  --vlan
    optional    string    query    Indicates the VLAN ID.
```

## Examples

1. Run `hcloud ManageOneSCHCS ListExternalNetworks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListExternalNetworks --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "query": {
    "cloud_infra_id": "value",
    "dvs_urn": "value",
    "limit": "value",
    "name": "value",
    "start": "value",
    "status": "value",
    "vlan": "value"
  }
}
```

```bash
hcloud ManageOneSCHCS ListExternalNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "fcnetworks": [
    {
      "az_id": 1778,
      "cloud_infra_id": "READY",
      "create_time": "",
      "description": "",
      "dvs_urn": null,
      "id": "30000000222",
      "is_ip_mac_bind": "",
      "name": "aaa",
      "network_type": "uplink",
      "pg_urn": "subnet_2deb",
      "port_type": "",
      "project_id": "",
      "region_id": null,
      "status": "active",
      "user_id": "",
      "vlan_id": "0",
      "vlan_range": "",
      "vpc_id": "admin"
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
