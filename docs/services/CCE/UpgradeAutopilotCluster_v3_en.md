# UpgradeAutopilotCluster

This API is used to upgrade a cluster.
> - Cluster upgrade involves many operations on components. You are advised to upgrade your cluster on the CCE console, a more interactive and intuitive way to reduce operational risks.
> - Cluster upgrade APIs are available only upon request.

- Service: CCE (CCE)
- API Version: v3
- Request: `POST /autopilot/v3/projects/{{project_id}}/clusters/{{cluster_id}}/operation/upgrade`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --metadata.apiVersion
    required    string    body    **Definition**
    API version. The value is fixed at **v3** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **v3**
    
    **Default Value**
    v3
  --metadata.kind
    required    string    body    **Definition**
    API type. The value is fixed at **UpgradeTask** and cannot be changed.
    **Constraints**
    The value cannot be changed.
    **Range**
    - **UpgradeTask**
    
    **Default Value**
    UpgradeTask
  --spec.clusterUpgradeAction.addons.[N].addonTemplateName
    optional    string    body    **Details**:
    CCE add-on name
    **Constraints**:
    None
    **Options**:
    Names of the add-ons installed in the cluster. [For details about the add-ons installed in a cluster, see [Listing Add-on Instances](https://support.huaweicloud.com/en-us/api-cce-autopilot/ListAutopilotAddonInstances.html).](tag:hws)
  --spec.clusterUpgradeAction.addons.[N].operation
    optional    string    body    **Details**:
    Action for upgrading an add-on
    **Constraints**:
    None
    **Options**:
    **patch**: specifies that the add-on version will be upgraded.
  --spec.clusterUpgradeAction.addons.[N].values.{*}
    optional    object    body    **Details**:
    Add-on parameter list, in key-value pairs
    **Constraints**:
    None
  --spec.clusterUpgradeAction.addons.[N].version
    optional    string    body    **Details**:
    Target add-on version
    **Constraints**:
    The target add-on version must match the target cluster version. [For details about the version mapping, see [Listing Add-on Templates](https://support.huaweicloud.com/en-us/api-cce-autopilot/ListAutopilotAddonTemplates.html).](tag:hws)
    **Options**:
    N/A
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].nodeSelector.key
    optional    string    body    **Definition**
    Label key
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].nodeSelector.operator
    optional    string    body    **Definition**
    Logical operators of labels
    **Constraints**
    N/A
    **Range**
    - **in**: The value is in the list.
    - **notin** : The value is not in the list.
    - **exists** : The label exists.
    - **!** : The label does not exist.
    - **gt** : greater than
    - **lt** : less than
    
    **Default Value**
    N/A
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].nodeSelector.value.[N]
    optional    array<string>    body    **Definition**
    Label value
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  --spec.clusterUpgradeAction.nodeOrder.{*}.[N].priority
    optional    integer    body    **Definition**
    Priority of the current batch of nodes. A larger value indicates a higher priority.
    **Constraints**
    N/A
    **Range**
    Non-negative integer
    **Default Value**
    0
  --spec.clusterUpgradeAction.nodePoolOrder.{*}
    optional    integer    body    **Details**:
    Upgrade sequence of a node pool, in key-value pairs. **key** indicates the node pool ID. The value for the default node pool is **DefaultPool**. **value** indicates the node pool priority. The default value is **0**, which indicates the lowest priority. A larger value indicates a higher priority.
    **Constraints**:
    None
  --spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.scope
    optional    string    body    **Definition**
    Scope of the node upgrade batch
    **Constraints**
    N/A
    **Range**
    - **Cluster**: If the scope is set to a cluster, the upgrade batch will remain unchanged throughout the entire upgrade.
    - **NodePool**: If the scope is set to node pools, the upgrade batch will be reset for each individual node pool.
    **Default Value**
    Cluster
  --spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.userDefinedStep
    optional    integer    body    **Details** :
    Maximum number of nodes to be upgraded in a batch. Node pools will be upgraded in sequence. Nodes in node pools will be upgraded in batches. One node is upgraded in the first batch, two nodes in the second batch, and the number of nodes to be upgraded in each subsequent batch increases by a power of 2 until the maximum number of nodes to be upgraded in each batch is reached. The next cluster is upgraded after the previous one is upgraded.
    **Constraints** :
    None
    **Options** :
    1 to 120
    **Default value**:
    N/A
  --spec.clusterUpgradeAction.strategy.type
    optional    string    body    **Definition**
    Upgrade policy type
    **Constraints**
    Currently, only **inPlaceRollingUpdate** is supported.
    **Range**
    - **inPlaceRollingUpdate**: in-place upgrade
    
    **Default Value**
    N/A
  --spec.clusterUpgradeAction.targetVersion
    optional    string    body    **Details**:
    Target cluster version, for example, v1.23
    **Constraints**:
    You can only upgrade a cluster to a later version. Do not enter a value that is equal to or earlier than the current cluster version.
    **Options**:
    Supported cluster versions
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpgradeAutopilotCluster/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpgradeAutopilotCluster/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "metadata": {
      "apiVersion": "string",
      "kind": "string"
    },
    "spec": {
      "clusterUpgradeAction": {
        "addons": [
          {
            "addonTemplateName": "string",
            "operation": "string",
            "values": {
              "{*}": "value"
            },
            "version": "string"
          }
        ],
        "nodeOrder": {
          "{*}": [
            {
              "nodeSelector": {
                "key": "string",
                "operator": "string",
                "value": [
                  {}
                ]
              },
              "priority": 0
            }
          ]
        },
        "nodePoolOrder": {
          "{*}": 1
        },
        "strategy": {
          "inPlaceRollingUpdate": {
            "scope": "string",
            "userDefinedStep": 0
          },
          "type": "string"
        },
        "targetVersion": "string"
      }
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
hcloud CCE UpgradeAutopilotCluster/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  metadata.uid
    string    **Definition**
    Upgrade task ID. You can obtain the progress by calling the API for obtaining cluster upgrade task details.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterUpgradeAction.version
    string    **Definition**
    Current cluster version
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterUpgradeAction.targetVersion
    string    **Definition**
    Target cluster version, for example, **v1.23**
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterUpgradeAction.targetPlatformVersion
    string    **Definition**
    Platform version of the target cluster. This is an internal version of the cluster version and cannot be specified.
    **Constraints**
    N/A
    **Range**
    N/A
    **Default Value**
    N/A
  spec.clusterUpgradeAction.strategy.type
    string    **Definition**
    Upgrade policy type
    **Constraints**
    Currently, only **inPlaceRollingUpdate** is supported.
    **Range**
    - **inPlaceRollingUpdate**: in-place upgrade
    
    **Default Value**
    N/A
  spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.userDefinedStep
    integer    **Details** :
    Maximum number of nodes to be upgraded in a batch. Node pools will be upgraded in sequence. Nodes in node pools will be upgraded in batches. One node is upgraded in the first batch, two nodes in the second batch, and the number of nodes to be upgraded in each subsequent batch increases by a power of 2 until the maximum number of nodes to be upgraded in each batch is reached. The next cluster is upgraded after the previous one is upgraded.
    **Constraints** :
    None
    **Options** :
    1 to 120
    **Default value**:
    N/A
  spec.clusterUpgradeAction.strategy.inPlaceRollingUpdate.scope
    string    **Definition**
    Scope of the node upgrade batch
    **Constraints**
    N/A
    **Range**
    - **Cluster**: If the scope is set to a cluster, the upgrade batch will remain unchanged throughout the entire upgrade.
    - **NodePool**: If the scope is set to node pools, the upgrade batch will be reset for each individual node pool.
    **Default Value**
    Cluster
  spec.clusterUpgradeAction.config
    object    **Definition**
    Cluster configurations specified during an upgrade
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
  "metadata": {
    "uid": "976a33e2-f545-11ed-87af-0255ac1002c2"
  },
  "spec": {
    "clusterUpgradeAction": {
      "config": {},
      "strategy": {
        "inPlaceRollingUpdate": {
          "userDefinedStep": 20
        },
        "type": "inPlaceRollingUpdate"
      },
      "targetPlatformVersion": "cce.10",
      "targetVersion": "v1.23.8-r0",
      "version": "v1.19.16-r20"
    }
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
