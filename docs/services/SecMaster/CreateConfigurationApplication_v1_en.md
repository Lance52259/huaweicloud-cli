# CreateConfigurationApplication

This API is used to create a configuration application.

- Service: SecMaster (SecMaster)
- API Version: v1
- Request: `POST /v1/{{project_id}}/workspaces/{{workspace_id}}/components/{{component_id}}/configurations/application`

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
  --configuration.[N].list.[N].file_type
    required    string    body    **Definition**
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
  --configuration.[N].list.[N].param.{*}
    required    string    body    Parameter.
  --configuration.[N].config_status
    optional    string    body    **Definition**
    Node deployment status.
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
  --configuration.[N].list.[N].file_name
    optional    string    body    File name.
  --configuration.[N].list.[N].node_id
    optional    string    body    Node ID.
  --configuration.[N].list.[N].type
    optional    string    body    **Definition**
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
  --configuration.[N].node_id
    optional    string    body    Node ID.
  --configuration.[N].node_name
    optional    string    body    Node name.
  --configuration.[N].specification
    optional    string    body    Specifications.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud SecMaster CreateConfigurationApplication/v1 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud SecMaster CreateConfigurationApplication/v1 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "configuration": [
      {
        "config_status": "UN_SAVED",
        "list": [
          {
            "file_name": "string",
            "file_type": "JVM",
            "node_id": "909494e3-558e-46b6-a9eb-07a8e18ca621",
            "param": {
              "{*}": "value"
            },
            "type": "HISTORY"
          }
        ],
        "node_id": "00000000-0000-0000-0000-000000000000",
        "node_name": "string",
        "specification": "string"
      }
    ]
  },
  "path": {
    "component_id": "value",
    "project_id": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud SecMaster CreateConfigurationApplication/v1 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apply_fail_list.[N].component_id
    string    Component ID.
  apply_fail_list.[N].component_name
    string    Component name.
  apply_fail_list.[N].config_status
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
  apply_fail_list.[N].create_time
    integer    Millisecond timestamp.
  apply_fail_list.[N].fail_deploy_message
    string    Deployment failure message.
  apply_fail_list.[N].ip_address
    string    IP address.
  apply_fail_list.[N].list.[N].component_id
    string    Component ID.
  apply_fail_list.[N].list.[N].configuration_id
    string    Configuration ID.
  apply_fail_list.[N].list.[N].file_name
    string    File name.
  apply_fail_list.[N].list.[N].file_path
    string    File path.
  apply_fail_list.[N].list.[N].file_type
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
  apply_fail_list.[N].list.[N].node_id
    string    Node ID.
  apply_fail_list.[N].list.[N].param
    string    Parameter.
  apply_fail_list.[N].list.[N].type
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
  apply_fail_list.[N].list.[N].version
    integer    Version.
  apply_fail_list.[N].monitor.cpu_idle
    string    Percentage of CPU idle time.
  apply_fail_list.[N].monitor.cpu_usage
    string    Current CPU usage.
  apply_fail_list.[N].monitor.disk_count
    string    Number of disk devices in the system.
  apply_fail_list.[N].monitor.disk_usage
    string    Current disk space usage.
  apply_fail_list.[N].monitor.down_pps
    string    Number of downloaded data packets per second.
  apply_fail_list.[N].monitor.health_status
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
  apply_fail_list.[N].monitor.heart_beat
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
  apply_fail_list.[N].monitor.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  apply_fail_list.[N].monitor.memory_cache
    string    Memory size of cached data.
  apply_fail_list.[N].monitor.memory_count
    string    Number of physical memory modules.
  apply_fail_list.[N].monitor.memory_free
    string    Current free physical memory.
  apply_fail_list.[N].monitor.memory_shared
    string    Total memory shared by multiple processes.
  apply_fail_list.[N].monitor.memory_usage
    string    Used physical memory.
  apply_fail_list.[N].monitor.mini_on_online
    string    Online or not.
  apply_fail_list.[N].monitor.read_rate
    string    Disk read rate.
  apply_fail_list.[N].monitor.up_pps
    string    Number of uploaded data packets per second.
  apply_fail_list.[N].monitor.write_rate
    string    Disk write rate.
  apply_fail_list.[N].node_apply_fail_enum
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
  apply_fail_list.[N].node_expansion.custom_label
    string    Custom tag.
  apply_fail_list.[N].node_expansion.data_center
    string    Data center.
  apply_fail_list.[N].node_expansion.description
    string    Description.
  apply_fail_list.[N].node_expansion.maintainer
    string    Maintenance engineer.
  apply_fail_list.[N].node_expansion.network_plane
    string    Network plane.
  apply_fail_list.[N].node_expansion.node_id
    string    UUID
  apply_fail_list.[N].node_id
    string    Node ID.
  apply_fail_list.[N].node_name
    string    Node name.
  apply_fail_list.[N].private_ip_address
    string    IP address.
  apply_fail_list.[N].region
    string    Region.
  apply_fail_list.[N].specification
    string    Specifications.
  apply_fail_list.[N].vpc_endpoint_address
    string    VPC endpoint address.
  apply_fail_list.[N].vpc_endpoint_id
    string    VPC endpoint ID.
  apply_success_list.[N].component_id
    string    Component ID.
  apply_success_list.[N].component_name
    string    Component name.
  apply_success_list.[N].config_status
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
  apply_success_list.[N].create_time
    integer    Millisecond timestamp.
  apply_success_list.[N].fail_deploy_message
    string    Deployment failure message.
  apply_success_list.[N].ip_address
    string    IP address.
  apply_success_list.[N].list.[N].component_id
    string    Component ID.
  apply_success_list.[N].list.[N].configuration_id
    string    Configuration ID.
  apply_success_list.[N].list.[N].file_name
    string    File name.
  apply_success_list.[N].list.[N].file_path
    string    File path.
  apply_success_list.[N].list.[N].file_type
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
  apply_success_list.[N].list.[N].node_id
    string    Node ID.
  apply_success_list.[N].list.[N].param
    string    Parameter.
  apply_success_list.[N].list.[N].type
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
  apply_success_list.[N].list.[N].version
    integer    Version.
  apply_success_list.[N].monitor.cpu_idle
    string    Percentage of CPU idle time.
  apply_success_list.[N].monitor.cpu_usage
    string    Current CPU usage.
  apply_success_list.[N].monitor.disk_count
    string    Number of disk devices in the system.
  apply_success_list.[N].monitor.disk_usage
    string    Current disk space usage.
  apply_success_list.[N].monitor.down_pps
    string    Number of downloaded data packets per second.
  apply_success_list.[N].monitor.health_status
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
  apply_success_list.[N].monitor.heart_beat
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
  apply_success_list.[N].monitor.heart_beat_time
    integer    Time when the last heartbeat signal was received.
  apply_success_list.[N].monitor.memory_cache
    string    Memory size of cached data.
  apply_success_list.[N].monitor.memory_count
    string    Number of physical memory modules.
  apply_success_list.[N].monitor.memory_free
    string    Current free physical memory.
  apply_success_list.[N].monitor.memory_shared
    string    Total memory shared by multiple processes.
  apply_success_list.[N].monitor.memory_usage
    string    Used physical memory.
  apply_success_list.[N].monitor.mini_on_online
    string    Online or not.
  apply_success_list.[N].monitor.read_rate
    string    Disk read rate.
  apply_success_list.[N].monitor.up_pps
    string    Number of uploaded data packets per second.
  apply_success_list.[N].monitor.write_rate
    string    Disk write rate.
  apply_success_list.[N].node_apply_fail_enum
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
  apply_success_list.[N].node_expansion.custom_label
    string    Custom tag.
  apply_success_list.[N].node_expansion.data_center
    string    Data center.
  apply_success_list.[N].node_expansion.description
    string    Description.
  apply_success_list.[N].node_expansion.maintainer
    string    Maintenance engineer.
  apply_success_list.[N].node_expansion.network_plane
    string    Network plane.
  apply_success_list.[N].node_expansion.node_id
    string    UUID
  apply_success_list.[N].node_id
    string    Node ID.
  apply_success_list.[N].node_name
    string    Node name.
  apply_success_list.[N].private_ip_address
    string    IP address.
  apply_success_list.[N].region
    string    Region.
  apply_success_list.[N].specification
    string    Specifications.
  apply_success_list.[N].vpc_endpoint_address
    string    VPC endpoint address.
  apply_success_list.[N].vpc_endpoint_id
    string    VPC endpoint ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apply_success_list": [
    {
      "component_id": "1603635xxx1444",
      "component_name": "logstash",
      "config_status": "SAVE_AND_UN_APPLY",
      "create_time": 1756351117715,
      "node_id": "a3478ad5xxxbf7a",
      "node_name": "ecs-6xx9",
      "specification": "2U|4G|100G"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
