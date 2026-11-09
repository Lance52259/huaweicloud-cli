# MigrateNode

This API is used to migrate a node from a specified cluster to another cluster.

>The URL for cluster management is in the format of **https://Endpoint/uri, in which *uri* indicates the resource path, that is, the path for API access.

- Service: CCE (CCE)
- API Version: v3
- Request: `PUT /api/v3/projects/{{project_id}}/clusters/{{cluster_id}}/nodes/operation/migrateto/{{target_cluster_id}}`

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
    required    string    body    **Definition** 
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.os
    required    string    body    **Definition** 
    OS type, which must be accurate to the version number, for example, **Huawei Cloud EulerOS 2.0**. For details about the supported OSs, see [Node OSs](node-os.xml). 
    **Constraints** 
    If **alpha.cce/NodeImageID** is specified, the value of **os** must be the same as the OS of the private image. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --apiVersion
    optional    string    body    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v3
  --kind
    optional    string    body    **Definition**
    API type 
    **Constraints** 
    The value is fixed and cannot be changed.
    **Range** 
    N/A
    **Default Value** 
    MigrateNodesTask
  --spec.extendParam.DockerLVMConfigOverride
    optional    string    body    **Definition** 
    Docker data disk configuration items. 
    The disk type of the node to be migrated must match the disk type specified at node creation (that is, the value of **diskType** in **DockerLVMConfigOverride** must be the same as that specified during node creation). Ensure that the disk types of the nodes selected for a single API call are the same as those specified during the node creation. 
    Example of the default configuration: 
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear" 
    ```
    
    **Constraints**
    N/A 
    **Range** 
    The following fields are included:
    - **userLV**: (Optional) size of the user space, for example, **vgpaas/20%VG**
    - **userPath** (optional): mount path of the user space, for example, **/home/wqt-test** 
    - **diskType**: disk type. Only **evs**, **hdd**, and **ssd** are supported. 
    - **lvType**: type of a logic volume. The value can be **linear** or **striped**. 
    - **dockerThinpool**: Docker space size, for example, **vgpaas/60%VG** 
    - **kubernetesLV**: kubelet space size, for example, **vgpaas/20%VG** 
    
    **Default Value** 
    N/A
  --spec.extendParam.alpha.cce/NodeImageID
    optional    string    body    **Definition**
    ID of the user image used by the target OS. 
    > If **alpha.cce/NodeImageID** is specified, the value of **os** must be the same as the OS of the private image. 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.alpha.cce/postInstall
    optional    string    body    **Definition** 
    Post-installation script
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240.
    The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ``` 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.alpha.cce/preInstall
    optional    string    body    **Definition** 
    Pre-installation script 
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. 
    The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ```
    **Range** 
    N/A 
    **Default Value** 
    N/A
  --spec.extendParam.maxPods
    optional    integer    body    **Definition** 
    The maximum number of pods that can be created on a node, including the default system pods. This limit prevents the node from being overloaded with pods. The number of pods that can be created on a node is determined by multiple parameters. For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml). 
    **Constraints** 
    N/A 
    **Range** 
    16 to 256 
    **Default Value** 
    N/A
  --spec.login.removeSSHKey
    optional    boolean    body    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.login.removeUserPassword
    optional    boolean    body    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  --spec.login.sshKey
    optional    string    body    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  --spec.login.userPassword.password
    optional    string    body    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  --spec.login.userPassword.username
    optional    string    body    Login account. Defaults to **root**.
  --spec.runtime.name
    optional    string    body    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  --spec.runtime.runtimeClass
    optional    string    body    **Definition**:
    A container runtime type.
    **Constraints**:
    A secure runtime is available only on ECS (PM) nodes in CCE Turbo clusters when containerd is the container runtime.
    **Range**:
    - **runc**: standard runtime.
    - **kata**: secure runtime. It requires C6 or C7 series ECSs (PMs) running EulerOS 2.10.
    - **kuasar-vmm**: secure runtime v2. KC2, KI2, C7 and AC8H series ECSs (PMs) running HCE 2.0 are supported. The cluster version must be v1.28.15-r70, v1.29.15-r30, v1.30.14-r30, v1.31.10-r30, v1.32.6-r30, v1.33.5-r20, or later.
    
    **Default value**:
    runc
  --spec.serverConfig.rootVolume.cmkID
    optional    string    body    **Details**:
    User master key ID.
    [> For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).](tag:hws)
    [> For details about how to obtain the key ID, see [Querying the Key List](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).](tag:hws_hk)
    
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    It is left empty by default, which indicates that the EVS disks are not encrypted.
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

Run `hcloud CCE MigrateNode/v3 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CCE MigrateNode/v3 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "string",
    "kind": "string",
    "spec": {
      "extendParam": {
        "DockerLVMConfigOverride": "string",
        "alpha": {
          "cce/NodeImageID": "string",
          "cce/postInstall": "string",
          "cce/preInstall": "string"
        },
        "maxPods": 0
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
      "nodes": [
        {
          "uid": "string"
        }
      ],
      "os": "string",
      "runtime": {
        "name": "docker",
        "runtimeClass": "runc"
      },
      "serverConfig": {
        "rootVolume": {
          "cmkID": "string"
        }
      }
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
hcloud CCE MigrateNode/v3 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition** 
    API version 
    **Constraints** 
    The value is fixed and cannot be changed. 
    **Range** 
    N/A 
    **Default Value** 
    v3
  kind
    string    **Definition**
    API type 
    **Constraints** 
    The value is fixed and cannot be changed.
    **Range** 
    N/A
    **Default Value** 
    MigrateNodesTask
  spec.os
    string    **Definition** 
    OS type, which must be accurate to the version number, for example, **Huawei Cloud EulerOS 2.0**. For details about the supported OSs, see [Node OSs](node-os.xml). 
    **Constraints** 
    If **alpha.cce/NodeImageID** is specified, the value of **os** must be the same as the OS of the private image. 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.maxPods
    integer    **Definition** 
    The maximum number of pods that can be created on a node, including the default system pods. This limit prevents the node from being overloaded with pods. The number of pods that can be created on a node is determined by multiple parameters. For details, see [Maximum Number of Pods That Can Be Created on a Node](maxPods.xml). 
    **Constraints** 
    N/A 
    **Range** 
    16 to 256 
    **Default Value** 
    N/A
  spec.extendParam.DockerLVMConfigOverride
    string    **Definition** 
    Docker data disk configuration items. 
    The disk type of the node to be migrated must match the disk type specified at node creation (that is, the value of **diskType** in **DockerLVMConfigOverride** must be the same as that specified during node creation). Ensure that the disk types of the nodes selected for a single API call are the same as those specified during the node creation. 
    Example of the default configuration: 
    ```
    "DockerLVMConfigOverride":"dockerThinpool=vgpaas/90%VG;kubernetesLV=vgpaas/10%VG;diskType=evs;lvType=linear" 
    ```
    
    **Constraints**
    N/A 
    **Range** 
    The following fields are included:
    - **userLV**: (Optional) size of the user space, for example, **vgpaas/20%VG**
    - **userPath** (optional): mount path of the user space, for example, **/home/wqt-test** 
    - **diskType**: disk type. Only **evs**, **hdd**, and **ssd** are supported. 
    - **lvType**: type of a logic volume. The value can be **linear** or **striped**. 
    - **dockerThinpool**: Docker space size, for example, **vgpaas/60%VG** 
    - **kubernetesLV**: kubelet space size, for example, **vgpaas/20%VG** 
    
    **Default Value** 
    N/A
  spec.extendParam.alpha.cce/preInstall
    string    **Definition** 
    Pre-installation script 
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240. 
    The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ```
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.alpha.cce/postInstall
    string    **Definition** 
    Post-installation script
    **Constraints** 
    The characters of both the pre-installation and post-installation scripts are centrally calculated, and the total number of characters after transcoding cannot exceed 10,240.
    The input value must be encoded using Base64. The method is as follows: 
    ``` 
    echo -n "**" | base64 
    ``` 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.extendParam.alpha.cce/NodeImageID
    string    **Definition**
    ID of the user image used by the target OS. 
    > If **alpha.cce/NodeImageID** is specified, the value of **os** must be the same as the OS of the private image. 
    
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
  spec.login.sshKey
    string    **Details**:
    Name of the key pair used for login
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    N/A
  spec.login.userPassword.username
    string    Login account. Defaults to **root**.
  spec.login.userPassword.password
    string    If a username and a password are used to create a node, this field is shielded in the response body.
    A password must meet the following complexity requirements:
    - Contains 8 to 26 characters.
    - Contains at least three of the following character types: uppercase letters, lowercase letters, digits, and special characters (!@$%^-_=+[{}]:,./?~#*)
    - Cannot contain the username or the username spelled backwards.
    The **password** field must be salted during node creation. For details, see [Adding a Salt in the password Field When Creating a Node](add-salt.xml).
  spec.login.removeUserPassword
    boolean    **Definition** 
    Whether to remove the password login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no user password can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.login.removeSSHKey
    boolean    **Definition** 
    Whether to remove the key pair login setting of a node pool during the node pool update 
    **Constraints** 
    This parameter is supported only during node pool updates. If it is set to **true**, no SSH key can be specified. 
    **Range** 
    N/A 
    **Default Value** 
    false
  spec.runtime.name
    string    Container runtime:
    - Clusters of v1.25 or earlier: **docker**.
    - Clusters of v1.25 or later: Container runtime varies with the OS. For nodes running EulerOS 2.5 or EulerOS 2.8, the default container runtime is **docker**. For nodes running other OSs, the default container runtime is **containerd**.
  spec.runtime.runtimeClass
    string    **Definition**:
    A container runtime type.
    **Constraints**:
    A secure runtime is available only on ECS (PM) nodes in CCE Turbo clusters when containerd is the container runtime.
    **Range**:
    - **runc**: standard runtime.
    - **kata**: secure runtime. It requires C6 or C7 series ECSs (PMs) running EulerOS 2.10.
    - **kuasar-vmm**: secure runtime v2. KC2, KI2, C7 and AC8H series ECSs (PMs) running HCE 2.0 are supported. The cluster version must be v1.28.15-r70, v1.29.15-r30, v1.30.14-r30, v1.31.10-r30, v1.32.6-r30, v1.33.5-r20, or later.
    
    **Default value**:
    runc
  spec.serverConfig.rootVolume.cmkID
    string    **Details**:
    User master key ID.
    [> For details about how to obtain the key ID, see [Querying the List of CMKs](https://support.huaweicloud.com/en-us/api-dew/ListKeys.html).](tag:hws)
    [> For details about how to obtain the key ID, see [Querying the Key List](https://support.huaweicloud.com/intl/en-us/api-dew/ListKeys.html).](tag:hws_hk)
    
    **Constraints**:
    None
    **Options**:
    N/A
    **Default value**:
    It is left empty by default, which indicates that the EVS disks are not encrypted.
  spec.nodes.[N].uid
    string    **Definition** 
    Node ID. For details about how to obtain the value, see [How to Obtain Parameters in the API URI](cce_02_0271.xml). 
    **Constraints** 
    N/A 
    **Range** 
    N/A 
    **Default Value** 
    N/A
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
  "kind": "MigrateNodesTask",
  "spec": {
    "login": {
      "sshKey": "KeyPair-001"
    },
    "nodes": [
      {
        "uid": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      },
      {
        "uid": "yyyyyyyy-yyyy-yyyy-yyyy-yyyyyyyyyyyy"
      }
    ],
    "os": "EulerOS 2.5",
    "runtime": {
      "name": "docker"
    },
    "serverConfig": {
      "rootVolume": {
        "cmkID": "xxxxxxxx-xxxx-xxxx-xxxx-xxxxxxxxxxxx"
      }
    }
  },
  "status": {
    "jobID": "2ec9b78d-9368-46f3-8f29-d1a95622a568"
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
