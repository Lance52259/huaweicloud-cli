# ListAutopilotClusterMasterSnapshotTasks

This API is used to obtain a list of cluster backup task details.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3.1/projects/{{project_id}}/clusters/{{cluster_id}}/operation/snapshot/tasks`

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
hcloud CCE ListAutopilotClusterMasterSnapshotTasks/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**
    API version, which defaults to **v3.1**
    **Constraints**
    N/A
    **Range**
    - **v3.1**
    
    **Default Value**
    v3.1
  kind
    string    **Definition**
    Task type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.uid
    string    **Definition**
    Task ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.creationTimestamp
    string    **Definition**
    Task creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.updateTimestamp
    string    **Definition**
    Task update time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].kind
    string    **Definition**
    Task type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].apiVersion
    string    **Definition**
    API version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].metadata.uid
    string    **Definition**
    Task ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].metadata.creationTimestamp
    string    **Definition**
    Task creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].metadata.updateTimestamp
    string    **Definition**
    Task update time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].spec.items.[N].id
    string    **Definition**
    Subtask ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].spec.items.[N].type
    string    **Definition**
    Subtask type
    **Range**
    - **master-backup**: cluster EVS backup
    - **master-backup-rollback**: cluster EVS rollback
    **Default Value**
    N/A
  items.[N].spec.items.[N].status
    string    **Definition**
    Status
    **Range**
    - **Init**: initializing
    - **Queuing**: waiting
    - **Running**: running
    - **Pause**: paused
    - **Success**: succeeded
    - **Failed**: failed
    **Default Value**
    N/A
  items.[N].spec.items.[N].creationTimestamp
    string    **Definition**
    Task creation time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].spec.items.[N].updateTimestamp
    string    **Definition**
    Task update time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].spec.items.[N].message
    string    **Definition**
    Information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.phase
    string    **Definition**
    Task status
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.progress
    string    **Definition**
    Task progress
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.completionTime
    string    **Definition**
    Completion time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.latestBackupTime
    string    **Definition**
    Time of the latest backup
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v3.1",
  "items": [
    {
      "apiVersion": "v3.1",
      "kind": "SnapshotTask",
      "metadata": {
        "creationTimestamp": "2023-11-25 17:03:46.739012 +0800 CST",
        "uid": "87d326f9-46b0-486e-a4ba-1f82ec9315ed",
        "updateTimestamp": "2023-11-25 17:03:46.739027 +0800 CST"
      },
      "spec": {},
      "status": {
        "completionTime": "2023-11-25 17:03:46.739027 +0800 CST",
        "phase": "Running",
        "progress": "67"
      }
    }
  ],
  "kind": "List",
  "metadata": {},
  "status": {
    "latestBackupTime": "2023-11-25 17:03:47.980844 +0800 CST"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
