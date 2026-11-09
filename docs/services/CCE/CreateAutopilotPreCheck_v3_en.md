# CreateAutopilotPreCheck

This API is used to perform a pre-upgrade check for a cluster.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/precheck`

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
    API type. The value is fixed at **PreCheckTask** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - PreCheckTask
    
    **Default Value**
    PreCheckTask
  --spec.clusterID
    required    string    body    **Definition**
    Cluster ID
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.clusterVersion
    required    string    body    **Definition**
    Cluster version. The value is the patch version of the current cluster. You can log in to the console and view the version on the **Overview** page.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.targetVersion
    required    string    body    **Definition**
    Target version. If you enter a major version, the latest patch version is automatically selected.
    **Constraints**
    N/A
    **Range**
    Available cluster versions later than the current cluster version
    **Default Value**
    N/A
  --spec.skippedCheckItemList.[N].name
    optional    string    body    **Definition**
    Name of a skipped check item
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.skippedCheckItemList.[N].resourceSelector.key
    optional    string    body    **Details**:
    Tag key
    **Constraints**:
    None
    **Options**:
    - **node.uid**: node UID
    
    **Default Value** 
    N/A
  --spec.skippedCheckItemList.[N].resourceSelector.operator
    optional    string    body    **Details**:
    Logical operators of labels
    **Constraints**:
    None
    **Options**:
    - In
    
    **Default Value** 
    N/A
  --spec.skippedCheckItemList.[N].resourceSelector.values.[N]
    optional    array<string>    body    Tag value
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE CreateAutopilotPreCheck/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE CreateAutopilotPreCheck/v3 --skeleton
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
      "clusterVersion": "string",
      "skippedCheckItemList": [
        {
          "name": "string",
          "resourceSelector": {
            "key": "node.uid",
            "operator": "In",
            "values": [
              {}
            ]
          }
        }
      ],
      "targetVersion": "string"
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
hcloud CCE CreateAutopilotPreCheck/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**
    API version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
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
    Task ID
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
    "uid": "9991b45e-a2be-4b49-aca4-50a25fa6f81e"
  },
  "spec": {
    "clusterID": "8978deaa-1743-11ee-8e46-0255ac10004c",
    "clusterVersion": "v1.15.11-r1",
    "targetVersion": "v1.19.16-r80"
  },
  "status": {
    "addonCheckStatus": {
      "phase": "Init"
    },
    "clusterCheckStatus": {
      "phase": "Init"
    },
    "nodeCheckStatus": {
      "phase": "Init"
    },
    "phase": "Init"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
