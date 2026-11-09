# UpgradeNodePool

This API is used to synchronize the configurations of existing nodes in a node pool. 
> The URL for cluster management is in the format of **https://Endpoint/uri**, where **uri** specifies the resource path for API access.


- Service: CCE (CCE)
- API Version: v3
- Request: `POST /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodepools/{{nodepool_id}}/operation/upgrade`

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
    required    string    path    **Definition** 
    The node pool selected to be synchronized or upgraded 
    **Constraints** 
    N/A 
    **Range** 
    - Node pool ID: Synchronize the configuration of a specified node pool. For details about how to obtain the node pool ID, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    - **DefaultPool**: Upgrade the configuration of the default node pool. 
    
    **Default Value** 
    N/A
  --spec.nodePoolID
    required    string    body    NodePoolId。
  --apiVersion
    optional    string    body    API version. The value is fixed to v 3.
  --kind
    optional    string    body    API type. The value is fixed to Node Pool.
  --metadata.annotations.{*}
    optional    string    body    Annotations of a node pool in key-value pairs
  --metadata.creationTimestamp
    optional    string    body    Creation time.
  --metadata.name
    optional    string    body    Node pool name.
    
    > Naming rules:
    >
    > Enter 1 to 50 characters, starting with a lowercase letter and not ending with a hyphen (-). Only lowercase letters, digits, and hyphens (-) are allowed.
    >
    >  - You cannot create node pools named DefaultPool.
  --metadata.resourceVersion
    optional    integer    body    **Definition** 
    Timestamp of the last update time of a node pool 
    **Constraints** 
    The value is automatically recorded when a node pool is created and cannot be specified. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --metadata.uid
    optional    string    body    UID of the node pool. The value is automatically generated after the object is updated. A user-defined value will not take effect.
  --metadata.updateTimestamp
    optional    string    body    Update time.
  --spec.force
    optional    boolean    body    Indicates whether to forcibly reset a pod when the pod cannot be evicted.
  --spec.maxUnavailable
    optional    integer    body    -
  --spec.nodeIDs.[N]
    optional    array<string>    body    Node ID.
  --spec.nodeTemplate.lifeCycle.postInstall
    optional    string    body    **Definition** 
    Post-installation script. 
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ``` 
    
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.lifeCycle.preInstall
    optional    string    body    **Definition** 
    Pre-installation script. 
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ``` 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.nodeTemplate.lifeCycle.waitPostInstallFinish
    optional    boolean    body    **Definition** 
    Whether pods can be scheduled onto a node before the post-installation script has completed execution during node creation. If this parameter is not specified or is set to **false**, pods can be scheduled to an available node after the Kubernetes node is ready. If this parameter is set to **true**, pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Constraints** 
    N/A
    
    **Range** 
    - **false**: Pods can be scheduled to an available node after the Kubernetes node is ready. 
    - **true**: Pods can be scheduled to an available node only after the Kubernetes node is ready and the post-installation script has been executed. 
    
    **Default Value** 
    false
  --spec.nodeTemplate.login.removeSSHKey
    optional    boolean    body    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.nodeTemplate.login.removeUserPassword
    optional    boolean    body    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.nodeTemplate.login.sshKey
    optional    string    body    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  --spec.nodeTemplate.login.userPassword.password
    optional    string    body    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  --spec.nodeTemplate.login.userPassword.username
    optional    string    body    Login account. Defaults to **root**.
  --spec.nodeTemplate.volumeConfig.volumeResetPolicy
    optional    string    body    **Definition** 
    Policies for retaining disk data on a node during reset.
    If this parameter is not present or left blank, **reset_managed_volumes** is used by default to clear data disks managed by CCE.
    **Constraints** 
    When a custom volume is retained, the advanced settings for mounting it to a specified directory or using it as a persistent volume cannot be modified.
    **Options** 
    - **reset_managed_volumes**: Clear data disks managed by CCE.
    - **retain_custom_volumes**: Retain custom volumes (including volumes mounted to specified directories and volumes used as local persistent volumes). The cluster version must be v1.29.15-r90, v1.30.14-r90, v1.31.14-r50, v1.32.13-r20, v1.33.12-r0, v1.34.8-r0, v1.35.5-r0, v1.36.1-r10, or later.
    
    **Default Value** 
    reset_managed_volumes
  --spec.retryTimes
    optional    integer    body    -
  --spec.skippedNodes.[N]
    optional    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CCE UpgradeNodePool/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE UpgradeNodePool/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "metadata": {
      "annotations": {
        "{*}": "value"
      },
      "creationTimestamp": "string",
      "name": "string",
      "resourceVersion": 0,
      "uid": "string",
      "updateTimestamp": "string"
    },
    "spec": {
      "force": true,
      "maxUnavailable": 0,
      "nodeIDs": [
        {}
      ],
      "nodePoolID": "string",
      "nodeTemplate": {
        "lifeCycle": {
          "postInstall": "string",
          "preInstall": "string",
          "waitPostInstallFinish": true
        },
        "login": {
          "removeSSHKey": true,
          "removeUserPassword": true,
          "sshKey": "string",
          "userPassword": {
            "password": "string",
            "username": "string"
          }
        },
        "volumeConfig": {
          "volumeResetPolicy": "reset_managed_volumes"
        }
      },
      "retryTimes": 0,
      "skippedNodes": [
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
hcloud CCE UpgradeNodePool/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  jobid
    string    **Definition** 
    Job ID returned after the job is delivered. The job ID can be used to query the job execution status.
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
  "jobid": "7b9a1695-ab29-11ef-a522-0255ac101231"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
