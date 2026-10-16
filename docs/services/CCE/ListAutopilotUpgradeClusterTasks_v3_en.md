# ListAutopilotUpgradeClusterTasks

This API is used to obtain a list of cluster upgrade task details.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgrade/tasks`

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
hcloud CCE ListAutopilotUpgradeClusterTasks/v3 --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**
    API version, which defaults to **v3**
    **Constraints**
    N/A
    **Range**
    - **v3**
    
    **Default Value**
    v3
  kind
    string    **Definition**
    Resource type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  metadata.uid
    string    **Definition**
    Upgrade task ID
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
  items.[N].apiVersion
    string    **Definition**
    API version, which defaults to **v3**
    **Constraints**
    N/A
    **Range**
    - **v3**
    
    **Default Value**
    v3
  items.[N].kind
    string    **Definition**
    Resource type. It defaults to **UpgradeTask**.
    **Constraints**
    N/A
    **Range**
    - UpgradeTask
    
    **Default Value**
    UpgradeTask
  items.[N].metadata.uid
    string    **Definition**
    Upgrade task ID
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
  items.[N].spec.version
    string    **Definition**
    Source cluster version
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
  items.[N].spec.items
    object    **Definition**
    Additional information about an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.phase
    string    **Definition**
    Upgrade task status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Queuing**: waiting
    - **Running**
    - **Pause**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  items.[N].status.progress
    string    **Definition**
    Upgrade task progress
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  items.[N].status.completionTime
    string    **Definition**
    End time of an upgrade task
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
  "apiVersion": "v3",
  "items": [
    {
      "apiVersion": "v3",
      "kind": "UpgradeTask",
      "metadata": {
        "creationTimestamp": "2023-11-24 16:41:12.09236 +0800 CST",
        "uid": "f40cafed-7bf1-4c3b-b619-80113b4bbb18",
        "updateTimestamp": "2023-11-24 16:44:05.634206 +0800 CST"
      },
      "spec": {
        "targetVersion": "v1.19.16-r80",
        "version": "v1.17.17-r0"
      },
      "status": {
        "completionTime": "2023-11-24 16:44:05.634206 +0800 CST",
        "phase": "Success"
      }
    },
    {
      "apiVersion": "v3",
      "kind": "UpgradeTask",
      "metadata": {
        "creationTimestamp": "2023-11-24 19:54:35.194306 +0800 CST",
        "uid": "91755b96-5fd8-4a6a-bda1-983de9055996",
        "updateTimestamp": "2023-11-24 20:14:35.194306 +0800 CST"
      },
      "spec": {
        "targetVersion": "v1.23.8-r10",
        "version": "v1.19.16-r80"
      },
      "status": {
        "completionTime": "2023-11-24 20:14:35.194306 +0800 CST",
        "phase": "Success"
      }
    }
  ],
  "kind": "List",
  "metadata": {}
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
