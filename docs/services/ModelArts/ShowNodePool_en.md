# ShowNodePool

This API is used to obtain the details of a specified node pool. This API is used when you need to obtain the details about a node pool, such as the configuration, status, resource usage, or resource management. Before using this API, ensure that the node pool exists and you have the permission to access the node pool. After the API is called, the system returns the details about the node pool, including the node pool ID, name, number of nodes, status, creation time, and configuration parameters. If the node pool does not exist, the user does not have the permission to access the node pool, or the node pool is unavailable, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/nodepools/{{nodepool_name}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --nodepool_name
    required    string    path    **Definition**: Node pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --pool_name
    required    string    path    **Definition**: Resource pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --continue
    optional    string    query    **Definition**: Position of the previous page during pagination query.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    string    query    **Definition**: Number of records returned in a single pagination query.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowNodePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowNodePool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "nodepool_name": "value",
    "pool_name": "value",
    "project_id": "value"
  },
  "query": {
    "continue": "value",
    "limit": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowNodePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version.
    **Range**:
    - **v2**
  kind
    string    Node pool type. The options are as follows:
    - **NodePool**: node pool
  metadata.name
    string    **Definition**: Node pool name. You can specify the name. If not specified, the default name is used.
    **Range**: N/A
  spec.resources.flavor
    string    **Definition**: Resource flavor name, for example, **modelarts.vm.gpu.t4u8**.
    **Range**: N/A.
  spec.resources.count
    integer    **Definition**: Committed specifications.
    **Range**: N/A.
  spec.resources.maxCount
    integer    **Definition**: Elastic usage of the resource flavor. This parameter value is the same the **count** value in a physical pool.[ It is greater than or equal to the **count** value in a logical pool.](tag:hcs,hcso)
    **Range**: N/A.
  spec.resources.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  spec.resources.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  spec.resources.nodePool
    string    **Definition**: Node pool name, for example, **nodePool-1**.
    **Range**: N/A.
  spec.resources.taints.[N].key
    string    **Definition**: Key.
    **Range**: N/A
  spec.resources.taints.[N].value
    string    Value.
  spec.resources.taints.[N].effect
    string    Effect.
  spec.resources.labels.{*}
    string    **Definition**: Kubernetes label, in key-value pair format.
  spec.resources.tags.[N].key
    string    **Definition**: Key. The value cannot start with **CCE-** or **__type_baremetal**.
    **Range**: N/A
  spec.resources.tags.[N].value
    string    Value.
  spec.resources.network.vpc
    string    - **Definition**: VPC ID.
    **Range**: N/A.
  spec.resources.network.subnet
    string    **Definition**: Subnet ID.
    **Range**: N/A.
  spec.resources.network.securityGroups.[N]
    array<string>    **Definition**: Security group ID set.
  spec.resources.extendParams.dockerBaseSize
    string    **Definition**: Container image space of a node.
    **Range**:
    - **Specified**: The default value of dockerBaseSize ranges from **50** to **500**. However, the actual value is restricted by the container data disk size of the node.
    - **Unlimited**: *dockerBaseSize=\"0\, indicating that the container image space is not limited.
  spec.resources.extendParams.postInstall
    string    **Definition**: Post-installation script. The entered value must be encoded using Base64.
    **Range**: N/A.
  spec.resources.extendParams.runtime
    string    **Definition**: Container runtime.
    **Range**:
    - **docker**: Container runtime. It is the most commonly used container engine, which is used to create and manage container instances based on container images.
    - **containerd**: Industrial-grade container runtime. It focuses on container lifecycle management and is one of the core components at the bottom layer of Docker. It can also be deployed independently.
  spec.resources.extendParams.labelPolicyOnExistingNodes
    string    **Definition**: Kubernetes label update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  spec.resources.extendParams.taintPolicyOnExistingNodes
    string    **Definition**: Kubernetes taint update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  spec.resources.extendParams.tagPolicyOnExistingNodes
    string    **Definition**: Resource tag update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  spec.resources.extendParams.XParameterPlaneSubnet
    string    **Definition**: Subnet ID used for data transmission on the parameter plane between physical clusters. The value cannot be the same as the node subnet or container subnet.
    **Range**: N/A.
  spec.resources.extendParams.nodePoolName
    string    **Definition**: Name of the node pool specified by you. The value is a string of 2 to 50 characters, consisting of lowercase letters, hyphens (-), and digits. It must start with a lowercase letter and cannot end with a hyphen (-) or **-default**.
    **Range**: N/A.
  spec.resources.creatingStep.step
    integer    **Definition**: Step of a supernode.
    **Constraints**: N/A
    **Range**: Only the step contained in the resource specification details is supported.
    **Default Value**: N/A
  spec.resources.creatingStep.type
    string    **Definition**: Batch creation type.
    **Constraints**: N/A
    **Range**:
    - **hyperinstance**: supernode
    **Default Value**: N/A
  spec.resources.rootVolume.volumeType
    string    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
    - **SSD**: Ultra-high I/O disk
    - **GPSSD**: General-purpose SSD
    - **SAS**: High I/O disk
  spec.resources.rootVolume.size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  spec.resources.dataVolumes.[N].volumeType
    string    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
    - **SSD**: Ultra-high I/O disk
    - **GPSSD**: General-purpose SSD
    - **SAS**: High I/O disk
  spec.resources.dataVolumes.[N].size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  spec.resources.dataVolumes.[N].count
    integer    **Definition**: Number of disks.
    **Range**: N/A.
  spec.resources.dataVolumes.[N].extendParams.volumeGroup
    string    **Definition**: Name of a disk group, which is used to divide storage space.
    **Range**:
    - **vgpaas**: container disk.
    - **default**: common data disk, which is mounted in default mode.
    - **vguser**: common data disk, which is mounted to a specified path. The group name varies depending on the path, for example, **vguser1** and **vguser2**.
    - **vg-everest-localvolume-persistent**: common data disk, which is used as the persistent storage volume.
    - **vg-everest-localvolume-ephemeral**: common data disk, which is used as a temporary storage volume.
  spec.resources.volumeGroupConfigs.[N].volumeGroup
    string    **Definition**: Disk group name. Index of the volume group in the dataVolumes.
    **Range**: N/A.
  spec.resources.volumeGroupConfigs.[N].dockerThinPool
    integer    **Definition**: Percentage of data disks designated as container disks. This parameter can be specified only when **volumeGroup** is **vgpaas** (container disk).
    **Range**: N/A.
  spec.resources.volumeGroupConfigs.[N].lvmConfig.lvType
    string    **Definition**: LVM write mode.
    **Range**:
    - **linear**: Linear mode.
    - **striped**: Striped mode in which multiple disks are used to form a strip to improve disk performance.
  spec.resources.volumeGroupConfigs.[N].lvmConfig.path
    string    **Definition**: Disk mount path. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
    **Range**: N/A.
  spec.resources.volumeGroupConfigs.[N].types.[N]
    array<string>    **Definition**: Storage type. Options:
    - **volume**: Cloud hard disk. When **dataVolumes** is specified, the default value is used.
    - **local**: Local disk. This parameter must be specified when a local disk is used.
  spec.resources.os.name
    string    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  spec.resources.os.imageId
    string    **Definition**: OS image ID.
    **Range**: N/A.
  spec.resources.os.imageType
    string    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  spec.resources.os.autoMatch
    string    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  status.resources.creating.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  status.resources.creating.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  status.resources.creating.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  status.resources.creating.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  status.resources.creating.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  status.resources.creating.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  status.resources.available.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  status.resources.available.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  status.resources.available.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  status.resources.available.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  status.resources.available.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  status.resources.available.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  status.resources.abnormal.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  status.resources.abnormal.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  status.resources.abnormal.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  status.resources.abnormal.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  status.resources.abnormal.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  status.resources.abnormal.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  status.resources.deleting.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  status.resources.deleting.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  status.resources.deleting.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  status.resources.deleting.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  status.resources.deleting.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  status.resources.deleting.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "kind": "NodePool",
  "metadata": {
    "name": "nodepool-1"
  },
  "spec": {
    "resources": {
      "count": 1,
      "flavor": "modelarts.vm.2u4g.dcc",
      "maxCount": 1,
      "network": {
        "securityGroups": [
          "0a15b48d-06f1-41e4-b782-ade90087bf59"
        ],
        "subnet": "03796378-c356-4c14-826b-e4913aa9c8b9",
        "vpc": "277e9abc-0e6b-431a-9232-cfd25d5fc566"
      },
      "nodePool": "nodepool-1"
    }
  },
  "status": {
    "resources": {
      "available": {
        "azs": [
          {
            "az": "cn-north-7c",
            "count": 1
          }
        ],
        "count": 1,
        "flavor": "modelarts.vm.2u4g.dcc",
        "maxCount": 1,
        "nodePool": "nodepool-1"
      }
    }
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request. invalid nodepool name"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
