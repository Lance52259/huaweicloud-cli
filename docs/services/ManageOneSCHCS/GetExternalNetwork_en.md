# GetExternalNetwork

Querying Details About an External Network.


- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcvpc/external-networks/{{network_id}}`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --network_id
    required    string    path    Indicates the external network ID.
  --cloud_infra_id
    required    string    query    Indicates the cloud resource pool ID.
  --dvs_urn
    optional    string    query    Indicates the DVS URN.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS GetExternalNetwork --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS GetExternalNetwork --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "network_id": "value"
  },
  "query": {
    "cloud_infra_id": "value",
    "dvs_urn": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS GetExternalNetwork --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "cloud_infra_id": "READY",
  "create_time": "",
  "description": "aaaaaaa",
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
```

## Common Error Codes

No built-in error code data for this service.
