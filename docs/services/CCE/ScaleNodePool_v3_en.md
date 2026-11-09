# ScaleNodePool

This API is used to scale in or out a node pool. 
> The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.


- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/operation/scale`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --nodepool_id
    required    string    path    Node pool ID.
  --apiVersion
    required    string    body    API version. The value is fixed at **v3**.
  --kind
    required    string    body    API type. The value is fixed at **NodePool**.
  --spec.desiredNodeCount
    required    integer    body    **Definition** 
    Desired total number of nodes in the node pool. During scale-out, it is the number of existing nodes plus the number of nodes to be added. During scale-in, it is the number of existing nodes minus the number of nodes to be removed. 
    **Constraints** 
    This parameter is mandatory. If it is omitted, the default value **0** is used. This will result in the deletion of all nodes in the node pool scaling group. 
    **Range** 
    0 or a positive integer
    **Default Value**
    0
  --spec.scaleGroups.[N]
    required    array<string>    body    Scaling group name
  --spec.options.billingConfigOverride.billingMode
    optional    integer    body    Billing mode of a node. The value can be **0** (pay-per-use) or **1** (yearly/monthly).
  --spec.options.billingConfigOverride.extendParam.isAutoPay
    optional    boolean    body    (Optional) Whether auto payment is enabled. If this parameter is left blank, the **isAutoPay** settings take effect.
  --spec.options.billingConfigOverride.extendParam.isAutoRenew
    optional    boolean    body    (Optional) Whether auto renewal is enabled. If this parameter is left blank, the **isAutoRenew** settings take effect.
  --spec.options.billingConfigOverride.extendParam.periodNum
    optional    integer    body    Yearly/Monthly duration. For monthly billing, the value falls between 1 and 9, while for yearly billing, it falls between 1 and 3.
  --spec.options.billingConfigOverride.extendParam.periodType
    optional    string    body    Yearly/Monthly billing mode. The value can be **year** or **month**.
  --spec.options.scalableChecking
    optional    string    body    Scale-out status check policy. Scale-out status check policy. The value can be **instant** (synchronous checks) or **async** (asynchronous checks). It defaults to **instant**.
  --spec.options.scalePolicy
    optional    string    body    **Definition**:
    Scale-out policy. This parameter can be empty and is valid only when multiple **scaleGroups** values are transferred.
    **Constraints**:
    N/A
    **Range**:
    - **AZBalance**: CCE attempts to balance the number of nodes in each AZ during a node pool scale-out. The flavor of each node is randomly specified in the selected scaling group. This policy simplifies configuration and reduces individual faults. It is suitable if there are no special requirements for node costs and AZs. Note: If resources in an AZ are insufficient, the nodes that should be added in this AZ will be added in other AZs, which may cause uneven node distribution among AZs. If this issue occurs, you can add nodes in this AZ again when the resources in the AZ are sufficient.
      > If ECS resources are sufficient, the following example illustrates a scale-out under the **AZBalance** policy. At the start, the cluster has five **flavor1** nodes in AZ 1, five **flavor2** nodes in AZ 1, and no **flavor3** nodes in AZ 2. When 10 nodes are added, none are placed in AZ 1 and all 10 are placed in AZ 2, resulting in five **flavor1** nodes in AZ 1, five **flavor2** nodes in AZ 1, and 10 **flavor3** nodes in AZ 2. When 20 nodes are added, five are placed in AZ 1 and 15 in AZ 2, resulting in seven or eight **flavor1** nodes in AZ 1, eight or seven **flavor2** nodes in AZ 1, and 15 **flavor3** nodes in AZ 2.
    - **Random**: When a node pool is expanded, the system randomly selects an AS group from the delivered scaleGroups list for capacity expansion. (The system preferentially evenly allocates resources to each AS group.)
    
    **Default value**: 
    Random
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE ScaleNodePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE ScaleNodePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "desiredNodeCount": 0,
      "options": {
        "billingConfigOverride": {
          "billingMode": 0,
          "extendParam": {
            "isAutoPay": true,
            "isAutoRenew": true,
            "periodNum": 0,
            "periodType": "string"
          }
        },
        "scalableChecking": "string",
        "scalePolicy": "AZBalance"
      },
      "scaleGroups": [
        {}
      ]
    }
  },
  "path": {
    "cluster_id": "value",
    "nodepool_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE ScaleNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 202) fields:

```text
  orderID
    string    **Definition** 
    Order ID, which is returned only when yearly/monthly nodes are added 
    **Range** 
    N/A
```

## Output Examples

### Successful response example (HTTP 202)

```json
{
  "orderID": "CS2504231542LJVS6"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
