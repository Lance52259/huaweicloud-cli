# ListUpgradeWorkFlows

Obtain a list of historical cluster upgrade booting tasks.


- Service: CCE (CCE)
- API Version: v3
- Request: `GET /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgradeworkflows`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
```

## Examples

```bash
hcloud CCE ListUpgradeWorkFlows/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  kind
    string    **Definition**
    API type. The value is fixed at **List** and cannot be changed.
    **Constraints**
    The value is fixed.
    **Range**
    - **List**
    
    **Default Value**
    List
  apiVersion
    string    **Definition**
    API version. The value is fixed at **v3** and cannot be changed.
    **Constraints**
    The value is fixed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  items.[N].kind
    string    **Definition**
    API type. The value is fixed at **WorkFlowTask** and cannot be changed.
    **Constraints**
    The value is fixed.
    **Range**
    - **WorkFlowTask**
    
    **Default Value**
    WorkFlowTask
  items.[N].apiVersion
    string    **Definition**
    API version. The value is fixed at **v3** and cannot be changed.
    **Constraints**
    The value is fixed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  items.[N].metadata.uid
    string    **Definition** 
    Unique ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].metadata.name
    string    **Definition** 
    Resource name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].metadata.labels.{*}
    string    **Definition** 
    Resource labels in key-value pairs. This is a reserved field. Inputting values will not work. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].metadata.annotations.{*}
    string    **Definition** 
    Resource annotations in the format of key-value pairs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].metadata.updateTimestamp
    string    **Definition** 
    Update time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  items.[N].spec.clusterID
    string    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].spec.clusterVersion
    string    **Definition**
    Current cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].spec.targetVersion
    string    **Definition**
    Target cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.phase
    string    **Definition**
    Execution status of the cluster upgrade process
    **Constraints**
    N/A
    **Range**
    - **Init**: No task is running in the upgrade process.
    - **Running**: Some tasks in the upgrade process are being executed.
    - **Pending**: A task in the upgrade process failed to be executed.
    - **Success**: All tasks in the upgrade process have been executed.
    - **Cancel**: The upgrade process has been canceled.
    
    **Default Value**
    N/A
  items.[N].status.pointStatuses.[N].taskType
    string    **Definition**
    Cluster upgrade task type
    **Constraints**
    N/A
    **Range**
    - **Cluster**: a cluster upgrade task
    - **PreCheck**: a cluster pre-upgrade check task
    - **Rollback**: a cluster rollback task
    - **Snapshot**: a cluster upgrade snapshot task
    - **PostCheck**: a cluster post-upgrade check task
    
    **Default Value**
    N/A
  items.[N].status.pointStatuses.[N].taskID
    string    **Definition**
    Upgrade task ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.pointStatuses.[N].status
    string    **Definition**
    Cluster upgrade status
    **Constraints**
    N/A
    **Range**
    - **Init**: The task is in the initial state.
    - **Queuing**: The task has entered the execution queue.
    - **Running**: The task starts to be executed.
    - **Success**: The task has been executed.
    - **Failed**: The task failed to be executed.
    
    **Default Value**
    N/A
  items.[N].status.pointStatuses.[N].startTimeStamp
    string    **Definition**
    Start time of an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.pointStatuses.[N].endTimeStamp
    string    **Definition**
    End time of an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.pointStatuses.[N].expireTimeStamp
    string    **Definition**
    Expiration time of an upgrade task (only for pre-upgrade check tasks)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.lineStatuses.[N].startPoint.taskType
    string    **Definition**
    Cluster upgrade task type
    **Constraints**
    N/A
    **Range**
    - **Cluster**: a cluster upgrade task
    - **PreCheck**: a cluster pre-upgrade check task
    - **Rollback**: a cluster rollback task
    - **Snapshot**: a cluster upgrade snapshot task
    - **PostCheck**: a cluster post-upgrade check task
    
    **Default Value**
    N/A
  items.[N].status.lineStatuses.[N].endPoint.taskType
    string    **Definition**
    Cluster upgrade task type
    **Constraints**
    N/A
    **Range**
    - **Cluster**: a cluster upgrade task
    - **PreCheck**: a cluster pre-upgrade check task
    - **Rollback**: a cluster rollback task
    - **Snapshot**: a cluster upgrade snapshot task
    - **PostCheck**: a cluster post-upgrade check task
    
    **Default Value**
    N/A
  items.[N].status.lineStatuses.[N].critical
    boolean    **Definition**
    Whether it is a key line. An upgrade cannot be canceled if the key line is not executed.
    **Constraints**
    N/A
    **Range**
    - **true**: The line is a key line.
    - **false** : The line is not a key line.
    
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "WorkFlowTask",
      "metadata": {
        "creationTimestamp": "2023-11-24 08:39:15.894417 +0000 UTC",
        "uid": "730f5577-38ef-448c-b4a7-c6878fbefdda",
        "updateTimestamp": "2023-11-25 02:57:25.718567 +0000 UTC"
      },
      "spec": {
        "clusterID": "b4b9e60f-8aa2-11ee-af09-0255ac10004f",
        "clusterVersion": "v1.17.17-r0",
        "targetVersion": "v1.19.16-r80"
      },
      "status": {
        "lineStatuses": [
          {
            "critical": true,
            "endPoint": {
              "taskType": "Cluster"
            },
            "startPoint": {
              "taskType": "PreCheck"
            }
          },
          {
            "critical": false,
            "endPoint": {
              "taskType": "PostCheck"
            },
            "startPoint": {
              "taskType": "Cluster"
            }
          }
        ],
        "phase": "Cancel",
        "pointStatuses": [
          {
            "endTimeStamp": "2023-11-24 08:45:00.000000 +0000 UTC",
            "expireTimeStamp": "2023-11-24 09:45:00.000000 +0000 UTC",
            "startTimeStamp": "2023-11-24 08:40:00.000000 +0000 UTC",
            "status": "Success",
            "taskID": "f61e008c-1600-41c0-9bde-121de5a30660",
            "taskType": "PreCheck"
          },
          {
            "taskType": "Snapshot"
          },
          {
            "taskType": "Cluster"
          },
          {
            "taskType": "PostCheck"
          }
        ]
      }
    }
  ],
  "kind": "List"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
