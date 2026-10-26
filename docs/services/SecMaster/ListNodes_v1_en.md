# ListNodes

Node to be queried.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    optional    integer    query    **Definition**
    Data volume.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --node_id
    optional    string    query    Node ID.
  --node_name
    optional    string    query    Node name.
  --offset
    optional    integer    query    **Definition**
    Offset.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --sort_dir
    optional    string    query    **Definition**
    Directory sorting.
    - **asc**: ascending order
    - **desc**: descending order
    
    **Constraints**
    N/A
    **Range**
    - **asc**
    - **desc**
    
    **Default Value**
    N/A
  --sort_key
    optional    integer    query    Constraints
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListNodes/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListNodes/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "node_id": "value",
    "node_name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListNodes/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Number of nodes.
  records.[N].create_by
    string    IAM user ID.
  records.[N].create_time
    integer    Millisecond timestamp.
  records.[N].description.error_code
    string    Error code.
  records.[N].description.error_msg
    string    Error message.
  records.[N].device_type
    string    Device type.
  records.[N].ip_address
    string    IP address.
  records.[N].monitor.cpu_idle
    string    Percentage of CPU idle time.
  records.[N].monitor.cpu_usage
    string    Current CPU usage.
  records.[N].monitor.disk_count
    string    Number of disk devices in the system.
  records.[N].monitor.disk_usage
    string    Current disk space usage.
  records.[N].monitor.down_pps
    string    Number of downloaded data packets per second.
  records.[N].monitor.health_status
    string    **Definition**
    Health status of nodes.
    **NORMAL**: normal
    - **ANOMALIES**: abnormal
    - **FAULTS**: faulty
    - **LOST_CONTACT**: disconnected
    
    **Constraints**
    N/A
    **Range**
    - NORMAL
    - ANOMALIES
    - FAULTS
    - LOST_CONTACT
    
    **Default Value**
    N/A
  records.[N].monitor.heart_beat
    string    **Definition**
    Whether the node can successfully receive the heartbeat signal.
    - **ONLINE**: It is online.
    - **OFFLINE**: It is offline.
    
    **Constraints**
    N/A
    **Range**
    - **ONLINE**
    - **OFFLINE**
    
    **Default Value**
    N/A
  records.[N].monitor.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  records.[N].monitor.memory_cache
    string    Memory size of cached data.
  records.[N].monitor.memory_count
    string    Number of physical memory modules.
  records.[N].monitor.memory_free
    string    Current free physical memory.
  records.[N].monitor.memory_shared
    string    Total memory shared by multiple processes.
  records.[N].monitor.memory_usage
    string    Used physical memory.
  records.[N].monitor.mini_on_online
    string    Online or not.
  records.[N].monitor.read_rate
    string    Disk read rate.
  records.[N].monitor.up_pps
    string    Number of uploaded data packets per second.
  records.[N].monitor.write_rate
    string    Disk write rate.
  records.[N].node_expansion.custom_label
    string    Custom tag.
  records.[N].node_expansion.data_center
    string    Data center.
  records.[N].node_expansion.description
    string    Description.
  records.[N].node_expansion.maintainer
    string    Maintenance engineer.
  records.[N].node_expansion.network_plane
    string    Network plane.
  records.[N].node_expansion.node_id
    string    UUID
  records.[N].node_id
    string    UUID
  records.[N].node_name
    string    Tenant name.
  records.[N].os_type
    string    OS type.
  records.[N].private_ip_address
    string    IP address.
  records.[N].region
    string    Region.
  records.[N].specification
    string    Specifications.
  records.[N].subnet_id
    string    Subnet ID.
  records.[N].update_time
    integer    Millisecond timestamp.
  records.[N].vpc_endpoint_address
    string    VPC endpoint address.
  records.[N].vpc_endpoint_id
    string    VPC endpoint ID.
  records.[N].vpc_id
    string    UUID
  records.[N].vpcep_service_ip
    string    IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 22,
  "records": [
    {
      "create_by": "393d3606d69f48cf91741b14be9306d0",
      "create_time": 1713942792303,
      "device_type": "linux",
      "ip_address": "192.168.0.121",
      "monitor": {
        "cpu_idle": "11913795",
        "cpu_usage": "0.0",
        "disk_count": "100",
        "disk_usage": "13",
        "down_pps": "0.0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 1731341320240,
        "memory_cache": "2",
        "memory_count": "4",
        "memory_free": "1",
        "memory_shared": "1",
        "memory_usage": "2",
        "read_rate": "0.0",
        "up_pps": "0.0",
        "write_rate": "0.0"
      },
      "node_id": "121871a98ea042eb9b4deb313bfa460b",
      "node_name": "Z00899095",
      "os_type": "linux",
      "private_ip_address": "192.168.0.121",
      "region": "region_c",
      "specification": "2U|4G|100G",
      "subnet_id": "03e0bd60-c1cc-4204-8303-a15246d5eeb0",
      "update_time": 1726629459099,
      "vpc_endpoint_address": "192.168.0.151",
      "vpc_endpoint_id": "44705783-53a0-487a-9b53-64a8f7272114",
      "vpc_id": "025c1dd2-9cfb-4e24-af13-30e0f093f0f1",
      "vpcep_service_ip": "[\"192.168.0.200\",\"192.168.0.203\"]"
    },
    {
      "create_by": "393d3606d69f48cf91741b14be9306d0",
      "create_time": 1725505857525,
      "device_type": "linux",
      "ip_address": "192.168.0.198",
      "monitor": {
        "cpu_idle": "1.1710842E+8",
        "cpu_usage": "0.37406483",
        "disk_count": "190",
        "disk_usage": "9",
        "down_pps": "0.0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 1740557780070,
        "memory_cache": "3",
        "memory_count": "16",
        "memory_free": "13",
        "memory_shared": "1",
        "memory_usage": "1",
        "read_rate": "2.07",
        "up_pps": "0.0",
        "write_rate": "14.01"
      },
      "node_id": "5b5667a2-be31-46f9-bf11-363d007bdb25",
      "node_name": "ecs-z60055177-caijitest",
      "os_type": "linux",
      "private_ip_address": "192.168.0.198",
      "region": "region_c",
      "specification": "8U|16G|190G",
      "subnet_id": "03e0bd60-c1cc-4204-8303-a15246d5eeb0",
      "update_time": 1736938594406,
      "vpc_endpoint_address": "192.168.0.151",
      "vpc_endpoint_id": "44705783-53a0-487a-9b53-64a8f7272114",
      "vpc_id": "025c1dd2-9cfb-4e24-af13-30e0f093f0f1"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
