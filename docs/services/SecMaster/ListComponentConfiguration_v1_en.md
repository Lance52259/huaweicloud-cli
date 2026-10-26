# ListComponentConfiguration

This API is used to query component configurations.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `GET /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --component_id
    required    string    path    Component ID.
  --workspace_id
    required    string    path    Workspace ID.
  --limit
    optional    integer    query    Number of records on each page.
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
    optional    string    query    Sorting order. The value can be **ASC** or **DESC**.
  --sort_key
    optional    string    query    Sorting by attribute.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster ListComponentConfiguration/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster ListComponentConfiguration/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster ListComponentConfiguration/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Component configuration quantity.
  records.[N].component_id
    string    Component ID.
  records.[N].component_name
    string    Component name.
  records.[N].config_status
    string    **Definition**
    Node configuration status.
    - **UN_SAVED**: to be saved
    - **SAVE_AND_UN_APPLY**: to be applied
    - **MOVE_AND_UN_APPLY**: to be removed
    - **APPLYING**: being applied
    - **FAIL_APPLY**: failed to be applied
    - **APPLIED**: applied
    
    **Constraints**
    N/A
    **Range**
    - **UN_SAVED**
    - **SAVE_AND_UN_APPLY**
    - **MOVE_AND_UN_APPLY**
    - **APPLYING**
    - **FAIL_APPLY**
    - **APPLIED**
    
    **Default Value**
    N/A
  records.[N].create_time
    integer    Millisecond timestamp.
  records.[N].fail_deploy_message
    string    Deployment failure message.
  records.[N].ip_address
    string    IP address.
  records.[N].list.[N].component_id
    string    Component ID.
  records.[N].list.[N].configuration_id
    string    Configuration ID.
  records.[N].list.[N].file_name
    string    File name.
  records.[N].list.[N].file_path
    string    File path.
  records.[N].list.[N].file_type
    string    **Definition**
    File type.
    - **JVM** JVM configuration file type.
    - **LOG4J2**: Log4j2 log configuration file type
    - **YML**: YAML configuration file type
    
    **Constraints**
    N/A
    **Range**
    - **JVM**
    - **LOG4J2**
    - **YML**
    
    **Default Value**
    N/A
  records.[N].list.[N].node_id
    string    Node ID.
  records.[N].list.[N].param
    string    Parameter.
  records.[N].list.[N].type
    string    **Definition**
    Configuration type.
    - **HISTORY**: historical versions
    - **CURRENT_SAVE**: currently saved
    - **CURRENT_APPLY**: currently applied
    
    **Constraints**
    N/A
    **Range**
    - **HISTORY**
    - **CURRENT_SAVE**
    - **CURRENT_APPLY**
    
    **Default Value**
    N/A
  records.[N].list.[N].version
    integer    Version.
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
  records.[N].node_apply_fail_enum
    string    **Definition**
    Node application status and reason.
    - **COLLECTOR_USE**: The collector is in use and cannot be removed.
    - **NODE_OFFLINE**: The node is disconnected and cannot be applied.
    
    **Constraints**
    N/A
    **Range**
    - COLLECTOR_USE
    - NODE_OFFLINE
    
    **Default Value**
    N/A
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
    string    Node ID.
  records.[N].node_name
    string    Node name.
  records.[N].private_ip_address
    string    IP address.
  records.[N].region
    string    Region.
  records.[N].specification
    string    Specifications.
  records.[N].vpc_endpoint_address
    string    VPC endpoint address.
  records.[N].vpc_endpoint_id
    string    VPC endpoint ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 1,
  "records": [
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "config_status": "APPLIED",
      "create_time": 1768550588077,
      "list": [
        {
          "component_id": "1603635xxx1444",
          "configuration_id": "174",
          "file_name": "log4j2.properties",
          "file_type": "LOG4J2",
          "node_id": "9c77d412xxx89d2",
          "param": "{\"a.eventEol\":\"true\"}",
          "type": "CURRENT_APPLY"
        },
        {
          "component_id": "1603635xxx1444",
          "configuration_id": "174",
          "file_name": "jvm.options",
          "file_type": "JVM",
          "node_id": "9c77d412xxx89d2",
          "param": "{\"-Xmx\":\"2048M\"}",
          "type": "CURRENT_APPLY"
        }
      ],
      "node_id": "9c77d412xxx89d2",
      "node_name": "ecs-xxx-isap",
      "specification": "2U|4G|140G"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
