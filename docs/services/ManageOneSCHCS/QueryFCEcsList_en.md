# QueryFCEcsList

Query the ECS list. Fuzzy query based on the ECS name, ID, and IP address is supported.

- Service: ManageOneSCHCS (ManageOneSCHCS)
- API Version: v1
- Request: `GET /rest/orchestration/v3.0/fcecs/servers`
- Global service

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --X-Language
    optional    string    header    Indicates a language information.
  --cloud_infra_id
    required    string    query    Indicates the ID of the Cloud Resource Pool.
  --available_zone_id
    optional    string    query    Indicates the AZ ID.
  --cluster_id
    optional    string    query    Indicates the ID of the cluster.
  --is_fresh
    optional    string    query    Indicates whether to synchronize the ECS list data.
  --limit
    optional    integer    query    Indicates the number of data records displayed on each page. The value is a non-negative integer(max value 50).
  --network_id
    optional    string    query    Indicates the ID of the network associated with the ECS.
  --server_id
    optional    string    query    Indicates the ECS ID.
  --server_ip
    optional    string    query    Indicates the IP address of the ECS NIC. Fuzzy search is supported for a single IP address.
  --server_name
    optional    string    query    Indicates the ECS name. Fuzzy search is supported.
  --sg_id
    optional    string    query    Indicates the securityGroup ID.
  --start
    optional    integer    query    Indicates the start sequence number of the ECS to be searched for. The value is a non-negative integer. The default value is 0.
  --status
    optional    string    query    Indicates the ECS status. The value can be running, stopped, stopped, hibernated, creating, migrating, error, or unknown.
  --tags
    optional    string    query    ECS label, which can be queried in AND mode.
  --user_id
    optional    string    query    Indicates the USER ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ManageOneSCHCS QueryFCEcsList --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ManageOneSCHCS QueryFCEcsList --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "available_zone_id": "value",
    "cloud_infra_id": "value",
    "cluster_id": "value",
    "is_fresh": "value",
    "limit": 1,
    "network_id": "value",
    "server_id": "value",
    "server_ip": "value",
    "server_name": "value",
    "sg_id": "value",
    "start": 1,
    "status": "value",
    "tags": "value",
    "user_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ManageOneSCHCS QueryFCEcsList --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "servers": [
    {
      "available_zone_id": "cf604b5c-cfac-44db-afee-1dc090e0e0b9",
      "available_zone_name": "cf604b5c-cfac-44db-afee-1dc090e0e0b9",
      "cd_rom_status": null,
      "cloud_infra_id": "FC_fc-bj-2_192.168.132.121",
      "cluster_id": "urn:sites:310C06F5:clusters:116",
      "cluster_name": null,
      "cpu_quantity_limit": null,
      "cpu_usage_rate": "0.00",
      "create_time": "2019-02-27 04:09:40",
      "description": null,
      "disk_usage_rate": "0.00",
      "flavor": "1,512,20.0",
      "id": "11eabfec-4c0c-4fa7-9efc-9cd0912ab624",
      "ip_v4": "192.168.123.123",
      "ip_v6": "[]",
      "mem_usage_rate": "0.00",
      "name": "ecs-d167-3",
      "nics": [],
      "os_description": null,
      "os_type": null,
      "os_version": 0,
      "password": null,
      "product_id": "5e12eba2b1824d7ebc32c929c72eb0dc",
      "project_id": "629a45d5448b4dfaa0457315a3c44959",
      "region_id": "fc-bj-2",
      "status": "stopped",
      "tenancy": "2019-03-29 15:59:59",
      "tool_install_status": null,
      "tools_version": null,
      "type": null,
      "user_id": "7936d5d8cbad4a2984dec77d85d0a8d9",
      "user_name": null,
      "vm_id": "i-0000010D",
      "vm_spec_info": {
        "cpu_count": 1,
        "cpu_hot_plug": null,
        "cpu_reboot_count": null,
        "mem_hot_plug": null,
        "memory_count": 512,
        "memory_reboot_count": null,
        "support_cpu_hot_plug": false,
        "support_mem_hot_plug": false
      },
      "volumes": []
    }
  ],
  "total": 1
}
```

## Common Error Codes

No built-in error code data for this service.
