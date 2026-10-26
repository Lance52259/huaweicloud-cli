# ListServers

Queries servers.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/app-servers`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ip_addr
    optional    string    query    IP address. Fuzzy match is supported.
  --limit
    optional    integer    query    Number of records to be queried. The value ranges from 1 to 100. The default value is **10**.
  --machine_name
    optional    string    query    Server name. Fuzzy match is supported.
  --maintain_status
    optional    string    query    Server maintenance status. Options:
    **true**: in maintenance
    **false**: not in maintenance
  --offset
    optional    integer    query    Query offset. The default value is **0**.
  --scaling_auto_create
    optional    string    query    Whether to enable creation through auto-scaling:
    **true**: enable
    **false**: disable
  --server_group_id
    optional    string    query    Unique ID of a server group.
  --server_id
    optional    string    query    Unique ID of a server.
  --server_name
    optional    string    query    Server name. Fuzzy match is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListServers --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListServers --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ip_addr": "value",
    "limit": 1,
    "machine_name": "value",
    "maintain_status": "value",
    "offset": 1,
    "scaling_auto_create": "value",
    "server_group_id": "value",
    "server_id": "value",
    "server_name": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListServers --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  items.[N]
    array<string>    The maximum number of records in the returned server list is the maximum number of records on each page.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "items": [
    {
      "availability_zone": "cn-north-7a",
      "create_time": "2023-05-09T10:28:38.755Z",
      "description": "",
      "domain": "wksapp***.huawei.com",
      "flavor": {
        "id": "s2.large.2",
        "links": [
          {
            "rel": "self"
          },
          {
            "rel": "bookmark"
          }
        ]
      },
      "freeze": [],
      "host_address": [
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:**:**:75:06",
          "OS-EXT-IPS:port_id": "257f2ff5-fe85-4b9a-86c2-5dacb64ac78f",
          "OS-EXT-IPS:type": "FIXED",
          "addr": "192.*.*.145",
          "subnet_id": "a5842cb4-5718-4b0a-8b27-3a3e9c74f977",
          "tenant_type": "tenant",
          "version": 4,
          "vpc_id": "59785ba5-e5d5-4836-b9de-19f22ac15175"
        },
        {
          "OS-EXT-IPS-MAC:mac_addr": "fa:16:**:**:02:88",
          "OS-EXT-IPS:port_id": "c6fc6fcc-c99e-4604-b0e0-04e48246c7cd",
          "OS-EXT-IPS:type": "FIXED",
          "addr": "10.*.*.79",
          "subnet_id": "e851a83c-8696-48ea-b078-466fe9d361ae",
          "tenant_type": "resource_tenant",
          "version": 4,
          "vpc_id": "82f75215-9ae6-4e69-882c-fe4088324839"
        }
      ],
      "id": "573548db-9a6f-4b31-a5cb-d7aa40975466",
      "image_id": "ca8be629-112e-4865-b4fb-bbbca257f1d9",
      "instance_id": "4fa75b74-56bc-4a6b-b965-f2f139e17b5e",
      "machine_name": "APS-PR6KRMAL00",
      "maintain_status": false,
      "metadata": {
        "charging_mode": "0",
        "metering.resourcespeccode": "s2.large.2.win",
        "metering.resourcetype": "1"
      },
      "name": "APS-20230509102837-IVTU6S27OY",
      "order_id": "",
      "os_type": "Windows",
      "os_version": "Windows Server 2019 Datacenter 64bit",
      "ou_name": "",
      "product_info": {
        "architecture": "x86",
        "charge_mode": "0",
        "cloud_service_type": "hws.service.type.vdi",
        "contain_data_disk": false,
        "cpu": "2",
        "descriptions": "s2.large.2 Cloud Application General-Purpose | 2 vCPUs | 4 GB memory",
        "flavor_id": "s2.large.2",
        "is_gpu": false,
        "memory": "4096",
        "product_id": "workspace.appstream.general.xlarge.2",
        "resource_type": "hws.resource.type.workspace.appstream",
        "sessions": 1,
        "status": "abandon",
        "system_disk_size": "80",
        "system_disk_type": "SAS",
        "type": "BASE",
        "volume_product_type": "workspace"
      },
      "resource_pool_id": "10dd1a4f-ff85-4953-aa0f-2a37f28b6beb",
      "resource_pool_type": "private",
      "scaling_auto_create": false,
      "server_group_id": "a0890780-7ef2-4aaf-b56d-b25fb53b717e",
      "server_group_name": "Nas",
      "session_count": 1,
      "sid": "S-1-5-21-1213649063-4191095369-2401105760-1399",
      "status": "REGISTERED",
      "task_status": "null",
      "update_time": "2023-05-09T10:39:03.484Z",
      "vm_status": "ACTIVE"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
