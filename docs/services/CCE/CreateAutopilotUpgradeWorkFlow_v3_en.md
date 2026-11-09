# CreateAutopilotUpgradeWorkFlow

This API is used to create a cluster upgrade booting task. After the booting task is created by calling this API, start the check through the cluster pre-upgrade check.
The upgrade process task is used to control the execution process of the cluster upgrade task. The execution process is as follows: Pre-upgrade check -> Cluster upgrade -> Post-upgrade check.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgradeworkflows`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --apiVersion
    required    string    body    **Definition**
    API version. The value is fixed at **v3** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  --kind
    required    string    body    **Definition**
    API type. The value is fixed at **WorkFlowTask** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **WorkFlowTask**
    
    **Default Value**
    WorkFlowTask
  --spec.clusterID
    required    string    body    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.targetVersion
    required    string    body    **Definition**
    Target cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.clusterVersion
    optional    string    body    **Definition**
    Current cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateAutopilotUpgradeWorkFlow/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotUpgradeWorkFlow/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "clusterID": "string",
      "clusterVersion": "v1.23.4-r0",
      "targetVersion": "v1.25.2-r0"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE CreateAutopilotUpgradeWorkFlow/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 201) fields:

```text
  kind
    string    **Definition**
    API type. The value is fixed at **WorkFlowTask** and cannot be changed.
    **Constraints**
    The value is fixed.
    **Range**
    - **WorkFlowTask**
    
    **Default Value**
    WorkFlowTask
  apiVersion
    string    **Definition**
    API version. The value is fixed at **v3** and cannot be changed.
    **Constraints**
    The value is fixed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  metadata.uid
    string    **Definition** 
    Unique ID 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.name
    string    **Definition** 
    Resource name 
    **Constraints**
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.labels.{*}
    string    **Definition** 
    Resource labels in key-value pairs. This is a reserved field. Inputting values will not work. 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.annotations.{*}
    string    **Definition** 
    Resource annotations in the format of key-value pairs 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.updateTimestamp
    string    **Definition** 
    Update time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  metadata.creationTimestamp
    string    **Definition** 
    Creation time 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.clusterID
    string    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterVersion
    string    **Definition**
    Current cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.targetVersion
    string    **Definition**
    Target cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.phase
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
  status.pointStatuses.[N].taskType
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
  status.pointStatuses.[N].taskID
    string    **Definition**
    Upgrade task ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.pointStatuses.[N].status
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
  status.pointStatuses.[N].startTimeStamp
    string    **Definition**
    Start time of an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.pointStatuses.[N].endTimeStamp
    string    **Definition**
    End time of an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.pointStatuses.[N].expireTimeStamp
    string    **Definition**
    Expiration time of an upgrade task (only for pre-upgrade check tasks)
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.lineStatuses.[N].startPoint.taskType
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
  status.lineStatuses.[N].endPoint.taskType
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
  status.lineStatuses.[N].critical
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

### Successful response example (HTTP 201)

```json
{
  "apiVersion": "v3",
  "kind": "WorkFlowTask",
  "metadata": {
    "uid": "5ddfddfe-87db-11ec-b5e5-0255ac111914"
  },
  "spec": {
    "clusterID": "b4b9e60f-8aa2-11ee-af09-0255ac10004f",
    "clusterVersion": "v1.17.17-r0",
    "targetVersion": "v1.19.16-r80"
  },
  "status": {
    "lineStatuses": [
      {
        "endPoint": {
          "taskType": "Cluster"
        },
        "startPoint": {
          "taskType": "PreCheck"
        }
      },
      {
        "endPoint": {
          "taskType": "PostCheck"
        },
        "startPoint": {
          "taskType": "Cluster"
        }
      }
    ],
    "pointStatuses": [
      {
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
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
