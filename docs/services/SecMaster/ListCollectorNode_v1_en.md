# ListCollectorNode

This API is used to query the collection node list.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --health_status
    optional    string    query    **Definition**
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
  --ip_address
    optional    string    query    IP address.
  --limit
    optional    integer    query    Number of records on each page.
  --node_id
    optional    string    query    Node ID.
  --node_name
    optional    string    query    Node name.
  --offset
    optional    integer    query    Page number.
  --region
    optional    string    query    Region.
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
    optional    string    query    Sorting field.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListCollectorNode/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorNode/v1 --skeleton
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
    "health_status": "value",
    "ip_address": "value",
    "limit": 1,
    "node_id": "value",
    "node_name": "value",
    "offset": 1,
    "region": "value",
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].channel_instance_refer_count
    integer    Numerical value.
  records.[N].create_by
    string    IAM user ID.
  records.[N].custom_label
    string    Custom tag.
  records.[N].description
    string    Description.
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
  records.[N].project_id
    string    Project ID.
  records.[N].region
    string    Region.
  records.[N].specification
    string    Specifications.
  records.[N].update_time
    integer    Millisecond timestamp.
  records.[N].vpc_endpoint_address
    string    VPC endpoint address.
  records.[N].vpc_endpoint_id
    string    VPC endpoint ID.
  records.[N].vpc_id
    string    UUID
  records.[N].workspace_id
    string    Workspace ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "channel_instance_refer_count": 1,
      "ip_address": "8fc31805-f59c-4e1c-8ce9-cd0b0f08e4ec",
      "monitor": {
        "cpu_idle": "0",
        "cpu_usage": "0",
        "disk_count": "0",
        "disk_usage": "0",
        "down_pps": "0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 0,
        "memory_cache": "0",
        "memory_count": "0",
        "memory_free": "0",
        "memory_shared": "0",
        "memory_usage": "0",
        "read_rate": "0",
        "up_pps": "0",
        "write_rate": "0"
      },
      "node_expansion": {
        "data_center": "test",
        "network_plane": "37cf3665-bfd0-4fe7-ab3d-deeadcff5e50"
      },
      "node_id": "95cf3f44fd144595b84c5957fde4d739",
      "node_name": "ecs-secmaster-poc",
      "private_ip_address": "192.168.0.70",
      "region": "region_c",
      "specification": "4U|7G|100G",
      "vpc_endpoint_address": "X.X.X.X",
      "vpc_endpoint_id": "e2cded91-ddd0-4abc-8f0e-046a3e523e70"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
