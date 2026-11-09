# InplaceMigrateNode

This API is used to migrate a node from a specified cluster in place to another cluster. 

> The URL for cluster management is in the format of *https://Endpoint/uri*, in which *uri* indicates the resource path, that is, the path for API access.


- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/operation/in-place-migrateto/{{target_cluster_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml).
  --target_cluster_id
    required    string    path    **Definition** 
    Cluster ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range**
    N/A 
    **Default Value** 
    N/A
  --spec.nodes.[N].uid
    required    string    body    **Definition**:
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints**:
    N/A 
    **Range**:
    N/A 
    **Default Value**:
    N/A
  --apiVersion
    optional    string    body    **Definition**:
    API version 
    **Constraints**: 
    The value is fixed and cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    v3
  --kind
    optional    string    body    **Definition**:
    API type 
    **Constraints**:
    The value is fixed and cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    InPlaceMigrateNodesTask
  --spec.dataDiskCleanUpOption.enable
    optional    boolean    body    **Definition**:
    Whether to clean up data disks except the system disk on a node during in-place node migration 
    **Constraints**:
    N/A 
    **Range**:
    - **false**: Data disks except the system disk on the node are not cleaned up during in-place node migration. 
    - **true**: Data disks except the system disk on the node are cleaned up during in-place node migration. 
    
    **Default Value**: false
  --spec.dataDiskCleanUpOption.onFailure
    optional    string    body    **Definition**:
    The processing policy when the data disks of a node fails to be cleaned up during in-place node migration 
    **Constraints**: 
    N/A 
    **Range**:
    - **ignore**: If the data disks failed to be cleaned up, the system ignores the error and continues the operation. 
    - **abort**: If the data disks failed to be cleaned up, the system stops the operation immediately and reports an error. 
    
    **Default Value**:
    ignore
  --spec.extendParam.alpha.cce/postInstall
    optional    string    body    **Definition**:
    Post-installation script 
    **Constraints**:
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. 
    The input value must be encoded using Base64. The method is as follows: 
      ``` 
      echo -n "**" | base64 
      ```
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  --spec.extendParam.alpha.cce/preInstall
    optional    string    body    **Definition**:
    Pre-installation script 
    **Constraints**:
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. 
    The input value must be encoded using Base64. The method is as follows: 
      ```
      echo -n "**" | base64 
      ``` 
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  --spec.extendParam.waitPostInstallFinish
    optional    boolean    body    **Definition**:
    Whether pods can be scheduled to a node before the post-installation script has completed execution during in-place node migration. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    **Constraints**:
    N/A 
    **Range**: 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value**:
    false
  --status.jobID
    optional    string    body    **Definition** 
    Job ID, which is used by the caller to query the job progress. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A
    **Range** 
    N/A 
    **Default Value** 
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE InplaceMigrateNode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE InplaceMigrateNode/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "dataDiskCleanUpOption": {
        "enable": true,
        "onFailure": "string"
      },
      "extendParam": {
        "alpha": {
          "cce/postInstall": "string",
          "cce/preInstall": "string"
        },
        "waitPostInstallFinish": true
      },
      "nodes": [
        {
          "uid": "string"
        }
      ]
    },
    "status": {
      "jobID": "string"
    }
  },
  "path": {
    "cluster_id": "value",
    "project_id": "value",
    "target_cluster_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CCE InplaceMigrateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**:
    API version 
    **Constraints**: 
    The value is fixed and cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    v3
  kind
    string    **Definition**:
    API type 
    **Constraints**:
    The value is fixed and cannot be changed. 
    **Range**: 
    N/A 
    **Default Value**: 
    InPlaceMigrateNodesTask
  spec.nodes.[N].uid
    string    **Definition**:
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints**:
    N/A 
    **Range**:
    N/A 
    **Default Value**:
    N/A
  spec.dataDiskCleanUpOption.enable
    boolean    **Definition**:
    Whether to clean up data disks except the system disk on a node during in-place node migration 
    **Constraints**:
    N/A 
    **Range**:
    - **false**: Data disks except the system disk on the node are not cleaned up during in-place node migration. 
    - **true**: Data disks except the system disk on the node are cleaned up during in-place node migration. 
    
    **Default Value**: false
  spec.dataDiskCleanUpOption.onFailure
    string    **Definition**:
    The processing policy when the data disks of a node fails to be cleaned up during in-place node migration 
    **Constraints**: 
    N/A 
    **Range**:
    - **ignore**: If the data disks failed to be cleaned up, the system ignores the error and continues the operation. 
    - **abort**: If the data disks failed to be cleaned up, the system stops the operation immediately and reports an error. 
    
    **Default Value**:
    ignore
  spec.extendParam.alpha.cce/preInstall
    string    **Definition**:
    Pre-installation script 
    **Constraints**:
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. 
    The input value must be encoded using Base64. The method is as follows: 
      ```
      echo -n "**" | base64 
      ``` 
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  spec.extendParam.alpha.cce/postInstall
    string    **Definition**:
    Post-installation script 
    **Constraints**:
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. 
    The input value must be encoded using Base64. The method is as follows: 
      ``` 
      echo -n "**" | base64 
      ```
    
    **Range**:
    N/A 
    **Default Value**:
    N/A
  spec.extendParam.waitPostInstallFinish
    boolean    **Definition**:
    Whether pods can be scheduled to a node before the post-installation script has completed execution during in-place node migration. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    **Constraints**:
    N/A 
    **Range**: 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value**:
    false
  status.jobID
    string    **Definition** 
    Job ID, which is used by the caller to query the job progress. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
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
  "kind": "InPlaceMigrateNodesTask",
  "spec": {
    "dataDiskCleanUpOption": {
      "enable": true,
      "onFailure": "ignore"
    },
    "extendParam": {},
    "nodes": [
      {
        "uid": "d30a28c2-8402-11f1-be5d-0255ac1000f3"
      }
    ]
  },
  "status": {
    "jobID": "3f01b88d-8403-11f1-be5d-0255ac1000f3"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
