# ShowAutopilotUpgradeClusterTask

This API is used to obtain details about an upgrade task of a cluster. The task ID is obtained from the **uid** field in the response body after the cluster upgrade API is called.
> - Cluster upgrade involves many operations on components. You are advised to upgrade your cluster on the CCE console, a more interactive and intuitive way to reduce operational risks.
> - Cluster upgrade APIs are available only upon request.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgrade/tasks/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --task_id
    required    string    path    Upgrade task ID, obtained from the **uid** field in the response body after the cluster upgrade API is called.
```

## Examples

```bash
hcloud CCE ShowAutopilotUpgradeClusterTask/v3 --cli-profile=profileName --project_id=value --cluster_id=value --task_id=value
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
    Resource type. It defaults to **UpgradeTask**.
    **Constraints**
    N/A
    **Range**
    - UpgradeTask
    
    **Default Value**
    UpgradeTask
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
  spec.version
    string    **Definition**
    Source cluster version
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
  spec.items
    object    **Definition**
    Additional information about an upgrade task
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.phase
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
  status.progress
    string    **Definition**
    Upgrade task progress
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.completionTime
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
  "kind": "UpgradeTask",
  "metadata": {
    "creationTimestamp": "2022-12-16 13:40:20.75671 +0800 CST",
    "uid": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx",
    "updateTimestamp": "2022-12-16 13:40:20.756712 +0800 CST"
  },
  "spec": {
    "targetVersion": "v1.23.5-r0",
    "version": "v1.19.16-r4"
  },
  "status": {
    "completionTime": "2022-12-16 13:40:20.756712 +0800 CST",
    "phase": "Init",
    "progress": "0.00"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
