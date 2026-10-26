# DeleteNode

This API is used to delete a node.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `DELETE /v1/{{project_id}}/workspaces/{{workspace_id}}/nodes`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --delete_ids.[N]
    required    array<string>    body    Node ID.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster DeleteNode/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster DeleteNode/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "delete_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster DeleteNode/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  delete_fail_list.[N].create_by
    string    IAM user ID.
  delete_fail_list.[N].create_time
    integer    Millisecond timestamp.
  delete_fail_list.[N].description.error_code
    string    Error code.
  delete_fail_list.[N].description.error_msg
    string    Error message.
  delete_fail_list.[N].device_type
    string    Device type.
  delete_fail_list.[N].ip_address
    string    IP address.
  delete_fail_list.[N].monitor.cpu_idle
    string    Percentage of CPU idle time.
  delete_fail_list.[N].monitor.cpu_usage
    string    Current CPU usage.
  delete_fail_list.[N].monitor.disk_count
    string    Number of disk devices in the system.
  delete_fail_list.[N].monitor.disk_usage
    string    Current disk space usage.
  delete_fail_list.[N].monitor.down_pps
    string    Number of downloaded data packets per second.
  delete_fail_list.[N].monitor.health_status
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
  delete_fail_list.[N].monitor.heart_beat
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
  delete_fail_list.[N].monitor.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  delete_fail_list.[N].monitor.memory_cache
    string    Memory size of cached data.
  delete_fail_list.[N].monitor.memory_count
    string    Number of physical memory modules.
  delete_fail_list.[N].monitor.memory_free
    string    Current free physical memory.
  delete_fail_list.[N].monitor.memory_shared
    string    Total memory shared by multiple processes.
  delete_fail_list.[N].monitor.memory_usage
    string    Used physical memory.
  delete_fail_list.[N].monitor.mini_on_online
    string    Online or not.
  delete_fail_list.[N].monitor.read_rate
    string    Disk read rate.
  delete_fail_list.[N].monitor.up_pps
    string    Number of uploaded data packets per second.
  delete_fail_list.[N].monitor.write_rate
    string    Disk write rate.
  delete_fail_list.[N].node_expansion.custom_label
    string    Custom tag.
  delete_fail_list.[N].node_expansion.data_center
    string    Data center.
  delete_fail_list.[N].node_expansion.description
    string    Description.
  delete_fail_list.[N].node_expansion.maintainer
    string    Maintenance engineer.
  delete_fail_list.[N].node_expansion.network_plane
    string    Network plane.
  delete_fail_list.[N].node_expansion.node_id
    string    UUID
  delete_fail_list.[N].node_id
    string    UUID
  delete_fail_list.[N].node_name
    string    Tenant name.
  delete_fail_list.[N].os_type
    string    OS type.
  delete_fail_list.[N].private_ip_address
    string    IP address.
  delete_fail_list.[N].region
    string    Region.
  delete_fail_list.[N].specification
    string    Specifications.
  delete_fail_list.[N].subnet_id
    string    Subnet ID.
  delete_fail_list.[N].update_time
    integer    Millisecond timestamp.
  delete_fail_list.[N].vpc_endpoint_address
    string    VPC endpoint address.
  delete_fail_list.[N].vpc_endpoint_id
    string    VPC endpoint ID.
  delete_fail_list.[N].vpc_id
    string    UUID
  delete_fail_list.[N].vpcep_service_ip
    string    IP address.
  delete_success_list.[N].create_by
    string    IAM user ID.
  delete_success_list.[N].create_time
    integer    Millisecond timestamp.
  delete_success_list.[N].description.error_code
    string    Error code.
  delete_success_list.[N].description.error_msg
    string    Error message.
  delete_success_list.[N].device_type
    string    Device type.
  delete_success_list.[N].ip_address
    string    IP address.
  delete_success_list.[N].monitor.cpu_idle
    string    Percentage of CPU idle time.
  delete_success_list.[N].monitor.cpu_usage
    string    Current CPU usage.
  delete_success_list.[N].monitor.disk_count
    string    Number of disk devices in the system.
  delete_success_list.[N].monitor.disk_usage
    string    Current disk space usage.
  delete_success_list.[N].monitor.down_pps
    string    Number of downloaded data packets per second.
  delete_success_list.[N].monitor.health_status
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
  delete_success_list.[N].monitor.heart_beat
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
  delete_success_list.[N].monitor.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  delete_success_list.[N].monitor.memory_cache
    string    Memory size of cached data.
  delete_success_list.[N].monitor.memory_count
    string    Number of physical memory modules.
  delete_success_list.[N].monitor.memory_free
    string    Current free physical memory.
  delete_success_list.[N].monitor.memory_shared
    string    Total memory shared by multiple processes.
  delete_success_list.[N].monitor.memory_usage
    string    Used physical memory.
  delete_success_list.[N].monitor.mini_on_online
    string    Online or not.
  delete_success_list.[N].monitor.read_rate
    string    Disk read rate.
  delete_success_list.[N].monitor.up_pps
    string    Number of uploaded data packets per second.
  delete_success_list.[N].monitor.write_rate
    string    Disk write rate.
  delete_success_list.[N].node_expansion.custom_label
    string    Custom tag.
  delete_success_list.[N].node_expansion.data_center
    string    Data center.
  delete_success_list.[N].node_expansion.description
    string    Description.
  delete_success_list.[N].node_expansion.maintainer
    string    Maintenance engineer.
  delete_success_list.[N].node_expansion.network_plane
    string    Network plane.
  delete_success_list.[N].node_expansion.node_id
    string    UUID
  delete_success_list.[N].node_id
    string    UUID
  delete_success_list.[N].node_name
    string    Tenant name.
  delete_success_list.[N].os_type
    string    OS type.
  delete_success_list.[N].private_ip_address
    string    IP address.
  delete_success_list.[N].region
    string    Region.
  delete_success_list.[N].specification
    string    Specifications.
  delete_success_list.[N].subnet_id
    string    Subnet ID.
  delete_success_list.[N].update_time
    integer    Millisecond timestamp.
  delete_success_list.[N].vpc_endpoint_address
    string    VPC endpoint address.
  delete_success_list.[N].vpc_endpoint_id
    string    VPC endpoint ID.
  delete_success_list.[N].vpc_id
    string    UUID
  delete_success_list.[N].vpcep_service_ip
    string    IP address.
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
