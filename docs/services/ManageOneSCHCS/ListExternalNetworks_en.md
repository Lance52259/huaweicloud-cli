# ListExternalNetworks

Query the external network list.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/external-networks`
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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS ListExternalNetworks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS ListExternalNetworks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS ListExternalNetworks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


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
