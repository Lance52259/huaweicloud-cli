# ShowAutopilotPreCheck

This API is used to obtain details about a pre-upgrade check task of a cluster. The task ID is obtained from the **uid** field in the response body after the cluster check API is called.

- Service: CCE (CCE)
- API Version: v3
- Request: `GET /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/precheck/tasks/{{task_id}}`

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
hcloud CCE ShowAutopilotPreCheck/v3 --cli-profile=profileName --project_id=value --cluster_id=value --task_id=value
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
    Resource type, which defaults to **PreCheckTask**
    **Constraints**
    N/A
    **Range**
    - **PreCheckTask**
    
    **Default Value**
    PreCheckTask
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
    Target version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.skippedCheckItemList.[N].name
    string    **Definition**
    Name of a skipped check item
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.skippedCheckItemList.[N].resourceSelector.key
    string    **Definition**
    Label key
    **Constraints**
    N/A
    **Range**
    - Node UIDs
    
    **Default Value**
    N/A
  spec.skippedCheckItemList.[N].resourceSelector.values.[N]
    array<string>    **Definition**
    Label value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.skippedCheckItemList.[N].resourceSelector.operator
    string    **Definition**
    Logical operators of labels
    **Constraints**
    N/A
    **Range**
    - **In**
    
    **Default Value**
    N/A
  status.phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    - **Error**: An error occurred.
    
    **Default Value**
    N/A
  status.expireTimeStamp
    string    **Definition**
    Check result expiration time
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.message
    string    **Definition**
    Information, which typically indicates the log for execution errors
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].name
    string    **Definition**
    Check item name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].kind
    string    **Definition**
    Check item type
    **Constraints**
    N/A
    **Range**
    - **Exception**: An exception needs to be handled by the user.
    - **Risk**: A risk can be skipped after being confirmed by the user.
    
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].group
    string    **Definition**
    Check item group
    **Constraints**
    N/A
    **Range**
    - **LimitCheck**: cluster limit check
    - **MasterCheck**: master node check
    - **NodeCheck**: worker node check
    - **AddonCheck**: add-on check
    - **ExecuteException**: process error check
    
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].level
    string    **Definition**
    Check item risk level
    **Constraints**
    N/A
    **Range**
    - **Info**: information
    - **Warning**
    - **Fatal**: critical
    
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].message
    string    **Definition**
    Message
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].package
    string    **Definition**
    Component name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].sourceFile
    string    **Definition**
    Involved file path
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].nodeMsg
    string    **Definition**
    Node information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].field
    string    **Definition**
    Parameter value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].operation
    string    **Definition**
    Modification operation type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].originalValue
    string    **Definition**
    Original value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].value
    string    **Definition**
    Current value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].url
    string    **Definition**
    Request path, for example, **/apis/policy/v1beta1/podsecuritypolicies**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].userAgent
    string    **Definition**
    Client information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.nodeRisks.[N].NodeID
    string    **Definition**
    Worker node ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].addonTemplateName
    string    **Definition**
    Add-on template name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].alias
    string    **Definition**
    Add-on alias
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.clusterCheckStatus.itemsStatus.[N].errorCodes.[N]
    array<string>    **Definition**
    Error code
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].name
    string    **Definition**
    Check item name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].kind
    string    **Definition**
    Check item type
    **Constraints**
    N/A
    **Range**
    - **Exception**: An exception needs to be handled by the user.
    - **Risk**: A risk can be skipped after being confirmed by the user.
    
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].group
    string    **Definition**
    Check item group
    **Constraints**
    N/A
    **Range**
    - **LimitCheck**: cluster limit check
    - **MasterCheck**: master node check
    - **NodeCheck**: worker node check
    - **AddonCheck**: add-on check
    - **ExecuteException**: process error check
    
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].level
    string    **Definition**
    Check item risk level
    **Constraints**
    N/A
    **Range**
    - **Info**: information
    - **Warning**
    - **Fatal**: critical
    
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].message
    string    **Definition**
    Message
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].package
    string    **Definition**
    Component name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].sourceFile
    string    **Definition**
    Involved file path
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].nodeMsg
    string    **Definition**
    Node information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].field
    string    **Definition**
    Parameter value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].operation
    string    **Definition**
    Modification operation type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].originalValue
    string    **Definition**
    Original value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.configurationRisks.[N].value
    string    **Definition**
    Current value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].url
    string    **Definition**
    Request path, for example, **/apis/policy/v1beta1/podsecuritypolicies**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].userAgent
    string    **Definition**
    Client information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.nodeRisks.[N].NodeID
    string    **Definition**
    Worker node ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].addonTemplateName
    string    **Definition**
    Add-on template name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].riskSource.addonRisks.[N].alias
    string    **Definition**
    Add-on alias
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.addonCheckStatus.itemsStatus.[N].errorCodes.[N]
    array<string>    **Definition**
    Error code
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.uid
    string    **Definition**
    Node UID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.name
    string    **Definition**
    Node name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.status
    string    **Definition**
    Node status
    **Range**
    - **Build**: The node is being created.
    - **Installing**: The node is being accepted for management.
    - **Upgrading**: The node is being upgraded.
    - **Active**: The node is running normally.
    - **Abnormal**: The node is abnormal.
    - **Deleting**: The node is being deleted.
    - **Error**: The node is faulty.
    - **Repairing**: The node is being repaired. This status is generated only when the node restart self-healing policy is enabled for the node pool to which the node belongs. It is not generated when the basic self-healing policy is used. 
    - **RepairFailed**: The node fails to be repaired. This status is generated only when the node restart self-healing policy is enabled for the node pool to which the node belongs. It is not generated when the basic self-healing policy is used.
    
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].nodeInfo.nodeType
    string    **Definition**
    Node type
    **Range**
    - **master**: control plane node
    - **node**: data plane node
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].name
    string    **Definition**
    Check item name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].kind
    string    **Definition**
    Check item type
    **Constraints**
    N/A
    **Range**
    - **Exception**: An exception needs to be handled by the user.
    - **Risk**: A risk can be skipped after being confirmed by the user.
    
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].group
    string    **Definition**
    Check item group
    **Constraints**
    N/A
    **Range**
    - **LimitCheck**: cluster limit check
    - **MasterCheck**: master node check
    - **NodeCheck**: worker node check
    - **AddonCheck**: add-on check
    - **ExecuteException**: process error check
    
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].level
    string    **Definition**
    Check item risk level
    **Constraints**
    N/A
    **Range**
    - **Info**: information
    - **Warning**
    - **Fatal**: critical
    
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].phase
    string    **Definition**
    Status
    **Constraints**
    N/A
    **Range**
    - **Init**: initializing
    - **Running**
    - **Success**
    - **Failed**
    
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].message
    string    **Definition**
    Message
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].package
    string    **Definition**
    Component name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].sourceFile
    string    **Definition**
    Involved file path
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].nodeMsg
    string    **Definition**
    Node information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].field
    string    **Definition**
    Parameter value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].operation
    string    **Definition**
    Modification operation type
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].originalValue
    string    **Definition**
    Original value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.configurationRisks.[N].value
    string    **Definition**
    Current value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].url
    string    **Definition**
    Request path, for example, **/apis/policy/v1beta1/podsecuritypolicies**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.deprecatedAPIRisks.[N].userAgent
    string    **Definition**
    Client information
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.nodeRisks.[N].NodeID
    string    **Definition**
    Worker node ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.addonRisks.[N].addonTemplateName
    string    **Definition**
    Add-on template name
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].riskSource.addonRisks.[N].alias
    string    **Definition**
    Add-on alias
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  status.nodeCheckStatus.nodeStageStatus.[N].itemsStatus.[N].errorCodes.[N]
    array<string>    **Definition**
    Error code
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
  "kind": "PreCheckTask",
  "metadata": {
    "creationTimestamp": "2023-11-25 07:20:04.592972 +0000 UTC",
    "uid": "f61e008c-1600-41c0-9bde-121de5a30660",
    "updateTimestamp": "2023-11-25 07:21:05.518966 +0000 UTC"
  },
  "spec": {
    "clusterVersion": "v1.19.16-r4",
    "targetVersion": "v1.23.5-r0"
  },
  "status": {
    "addonCheckStatus": {
      "itemsStatus": [
        {
          "group": "AddonCheck",
          "kind": "Exception",
          "level": "Warning",
          "message": "check item succeed",
          "name": "AddonLimit",
          "phase": "Success",
          "riskSource": {}
        },
        {
          "group": "AddonCheck",
          "kind": "Exception",
          "level": "Fatal",
          "message": "check item succeed",
          "name": "CoreDNSConfLimit",
          "phase": "Success",
          "riskSource": {}
        }
      ],
      "phase": "Success"
    },
    "clusterCheckStatus": {
      "itemsStatus": [
        {
          "group": "LimitCheck",
          "kind": "Risk",
          "level": "Info",
          "message": "check item succeed",
          "name": "DeprecatedApiCheck",
          "phase": "Success",
          "riskSource": {}
        },
        {
          "group": "LimitCheck",
          "kind": "Risk",
          "level": "Warning",
          "message": "check item succeed",
          "name": "NodeContainerdPodRestartRisk",
          "phase": "Success",
          "riskSource": {}
        },
        {
          "group": "LimitCheck",
          "kind": "Exception",
          "level": "Fatal",
          "message": "check item succeed",
          "name": "ResiduePackageVersion",
          "phase": "Success",
          "riskSource": {}
        }
      ],
      "phase": "Success"
    },
    "expireTimeStamp": "2023-11-25 08:21:05.518966 +0000 UTC",
    "nodeCheckStatus": {
      "phase": "Success"
    },
    "phase": "Success"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
