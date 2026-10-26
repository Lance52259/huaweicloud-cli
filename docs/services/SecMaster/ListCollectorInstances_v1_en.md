# ListCollectorInstances

This API is used to query the list of collection channel instances.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/collector/channels/instances`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --workspace_id
    required    string    path    Workspace ID.
  --channel_id
    optional    string    query    Collection channel ID.
  --limit
    optional    integer    query    Number of records on each page.
  --node_id
    optional    string    query    Node ID.
  --node_name
    optional    string    query    Node name.
  --offset
    optional    integer    query    Page number.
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

Run `hcloud SecMaster ListCollectorInstances/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListCollectorInstances/v1 --skeleton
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
    "channel_id": "value",
    "limit": 1,
    "node_id": "value",
    "node_name": "value",
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListCollectorInstances/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Count.
  records.[N].channel_name
    string    Group name.
  records.[N].config_status
    string    **Definition**
    Configuration status of the collection channel.
    - **OK**: Completed
    - **CHANGE**: changed
    
    **Constraints**
    N/A
    **Range**
    - **OK**
    - **CHANGE**
    
    **Default Value**
    N/A
  records.[N].create_by
    string    IAM user ID.
  records.[N].mini_on_online
    boolean    Online or not.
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
  records.[N].node_name
    string    Group name.
  records.[N].private_ip_address
    string    IP address.
  records.[N].public_ip_address
    string    IP address.
  records.[N].read_write.accept_count
    integer    Numerical value.
  records.[N].read_write.accept_rate
    integer    Numerical value.
  records.[N].read_write.channel_id
    string    UUID
  records.[N].read_write.channel_instance_count
    integer    Number of collection channel instances.
  records.[N].read_write.heart_beat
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
  records.[N].read_write.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  records.[N].read_write.latest_transmission_time
    string    Last transmission time.
  records.[N].read_write.minion_id
    string    UUID
  records.[N].read_write.send_count
    integer    Numerical value.
  records.[N].read_write.send_rate
    integer    Numerical value.
  records.[N].region
    string    Region.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "channel_name": "test02",
      "config_status": "OK",
      "create_by": "393d3606d69f48cf91741b14be9306d0",
      "monitor": {
        "cpu_idle": "1.1710842E+8",
        "cpu_usage": "0.37406483",
        "disk_count": "190",
        "disk_usage": "9",
        "down_pps": "0.0",
        "health_status": "LOST_CONTACT",
        "heart_beat": "OFFLINE",
        "heart_beat_time": 1740557780000,
        "memory_cache": "3",
        "memory_count": "16",
        "memory_free": "13",
        "memory_shared": "1",
        "memory_usage": "1",
        "read_rate": "2.07",
        "up_pps": "0.0",
        "write_rate": "14.01"
      },
      "node_name": "ecs-z60055177-caijitest",
      "private_ip_address": "192.168.0.198",
      "public_ip_address": "192.168.0.198",
      "read_write": {
        "accept_count": 0,
        "accept_rate": 0,
        "channel_instance_count": 0,
        "heart_beat": "OFFLINE",
        "heart_beat_time": 0,
        "send_count": 0,
        "send_rate": 0
      },
      "region": "region_c"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
