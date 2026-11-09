# CreateNodePool

This API is used to create a node pool. This API is used when you need to create a node pool with specified configurations when you need to expand compute resources, optimize resource allocation, or deploy new services. Before using this API, ensure that you have the administrator permission and the node pool parameters (such as the number of nodes, specifications, and network configurations) are correctly set. After the creation, the node pool will be created and be available, and the related node information will be recorded. If you do not have the required permission, the parameter settings are incorrect, or system resources are insufficient, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodepools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    **Definition**: Resource pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --apiVersion
    required    string    body    **Definition**: API version.
    **Range**:
    - **v2**
  --kind
    required    string    body    **Definition**: Node pool type.
    **Range**:
    - **NodePool**: node pool
  --metadata.name
    required    string    body    **Definition**: Node pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/auto.renew
    optional    string    body    **Definition**: Specifies whether to automatically renew the subscription.
    **Constraints**: N/A
    **Range**:
    - **0**: auto-renewal disabled
    - **1**: auto-renewal enabled
    **Default Value**: **0**
  --metadata.annotations.os.modelarts/billing.mode
    optional    string    body    **Definition**: Billing mode.
    **Constraints**: N/A
    **Range**:
    - **0**: pay-per-use
    - **1**: yearly/monthly
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/order.id
    optional    string    body    **Definition**: Order ID, which is mandatory for creating a yearly/monthly resource or changing the billing mode.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/period.num
    optional    string    body    **Definition**: Subscription period on a yearly/monthly basis, for example, **2**. This parameter is mandatory when the billing mode is yearly/monthly.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/period.type
    optional    string    body    **Definition**: Subscription type on a yearly/monthly basis. This parameter is mandatory when the billing mode is yearly/monthly.
    **Constraints**: N/A
    **Range**:
    - **2**: month
    - **3**: year
    - **4**: hour
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/promotion.info
    optional    string    body    **Definition**: Discount selected on the operations platform.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/service.console.url
    optional    string    body    **Definition**: URL of the page displayed after the subscription order is paid.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.resources.azs.[N].az
    optional    string    body    **Definition**: AZ name.
    **Range**: N/A
  --spec.resources.azs.[N].count
    optional    integer    body    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  --spec.resources.count
    optional    integer    body    **Definition**: Committed specifications.
    **Range**: N/A.
  --spec.resources.creatingStep.step
    optional    integer    body    **Definition**: Step of a supernode.
    **Constraints**: N/A
    **Range**: Only the step contained in the resource specification details is supported.
    **Default Value**: N/A
  --spec.resources.creatingStep.type
    optional    string    body    **Definition**: Batch creation type.
    **Constraints**: N/A
    **Range**:
    - **hyperinstance**: supernode
    **Default Value**: N/A
  --spec.resources.dataVolumes.[N].count
    optional    integer    body    **Definition**: Number of disks.
    **Range**: N/A.
  --spec.resources.dataVolumes.[N].extendParams.volumeGroup
    optional    string    body    **Definition**: Name of a disk group, which is used to divide storage space.
    **Range**:
    - **vgpaas**: container disk.
    - **default**: common data disk, which is mounted in default mode.
    - **vguser**: common data disk, which is mounted to a specified path. The group name varies depending on the path, for example, **vguser1** and **vguser2**.
    - **vg-everest-localvolume-persistent**: common data disk, which is used as the persistent storage volume.
    - **vg-everest-localvolume-ephemeral**: common data disk, which is used as a temporary storage volume.
  --spec.resources.dataVolumes.[N].size
    optional    string    body    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  --spec.resources.dataVolumes.[N].volumeType
    optional    string    body    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
    - **SSD**: Ultra-high I/O disk
    - **GPSSD**: General-purpose SSD
    - **SAS**: High I/O disk
  --spec.resources.extendParams.XParameterPlaneSubnet
    optional    string    body    **Definition**: Subnet ID used for data transmission on the parameter plane between physical clusters. The value cannot be the same as the node subnet or container subnet.
    **Range**: N/A.
  --spec.resources.extendParams.dockerBaseSize
    optional    string    body    **Definition**: Container image space of a node.
    **Range**:
    - **Specified**: The default value of dockerBaseSize ranges from **50** to **500**. However, the actual value is restricted by the container data disk size of the node.
    - **Unlimited**: *dockerBaseSize=\"0\, indicating that the container image space is not limited.
  --spec.resources.extendParams.labelPolicyOnExistingNodes
    optional    string    body    **Definition**: Kubernetes label update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  --spec.resources.extendParams.nodePoolName
    optional    string    body    **Definition**: Name of the node pool specified by you. The value is a string of 2 to 50 characters, consisting of lowercase letters, hyphens (-), and digits. It must start with a lowercase letter and cannot end with a hyphen (-) or **-default**.
    **Range**: N/A.
  --spec.resources.extendParams.postInstall
    optional    string    body    **Definition**: Post-installation script. The entered value must be encoded using Base64.
    **Range**: N/A.
  --spec.resources.extendParams.runtime
    optional    string    body    **Definition**: Container runtime.
    **Range**:
    - **docker**: Container runtime. It is the most commonly used container engine, which is used to create and manage container instances based on container images.
    - **containerd**: Industrial-grade container runtime. It focuses on container lifecycle management and is one of the core components at the bottom layer of Docker. It can also be deployed independently.
  --spec.resources.extendParams.tagPolicyOnExistingNodes
    optional    string    body    **Definition**: Resource tag update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  --spec.resources.extendParams.taintPolicyOnExistingNodes
    optional    string    body    **Definition**: Kubernetes taint update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  --spec.resources.flavor
    optional    string    body    **Definition**: Resource flavor name, for example, **modelarts.vm.gpu.t4u8**.
    **Range**: N/A.
  --spec.resources.labels.{*}
    optional    string    body    **Definition**: Kubernetes label, in key-value pair format.
  --spec.resources.maxCount
    optional    integer    body    **Definition**: Elastic usage of the resource flavor. This parameter value is the same the **count** value in a physical pool.[ It is greater than or equal to the **count** value in a logical pool.](tag:hcs,hcso)
    **Range**: N/A.
  --spec.resources.network.securityGroups.[N]
    optional    array<string>    body    **Definition**: Security group ID set.
  --spec.resources.network.subnet
    optional    string    body    **Definition**: Subnet ID.
    **Range**: N/A.
  --spec.resources.network.vpc
    optional    string    body    - **Definition**: VPC ID.
    **Range**: N/A.
  --spec.resources.nodePool
    optional    string    body    **Definition**: Node pool name, for example, **nodePool-1**.
    **Range**: N/A.
  --spec.resources.os.autoMatch
    optional    string    body    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  --spec.resources.os.imageId
    optional    string    body    **Definition**: OS image ID.
    **Range**: N/A.
  --spec.resources.os.imageType
    optional    string    body    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  --spec.resources.os.name
    optional    string    body    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  --spec.resources.rootVolume.size
    optional    string    body    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  --spec.resources.rootVolume.volumeType
    optional    string    body    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
    - **SSD**: Ultra-high I/O disk
    - **GPSSD**: General-purpose SSD
    - **SAS**: High I/O disk
  --spec.resources.tags.[N].key
    optional    string    body    **Definition**: Key. The value cannot start with **CCE-** or **__type_baremetal**.
    **Range**: N/A
  --spec.resources.tags.[N].value
    optional    string    body    Value.
  --spec.resources.taints.[N].effect
    optional    string    body    Effect.
  --spec.resources.taints.[N].key
    optional    string    body    **Definition**: Key.
    **Range**: N/A
  --spec.resources.taints.[N].value
    optional    string    body    Value.
  --spec.resources.volumeGroupConfigs.[N].dockerThinPool
    optional    integer    body    **Definition**: Percentage of data disks designated as container disks. This parameter can be specified only when **volumeGroup** is **vgpaas** (container disk).
    **Range**: N/A.
  --spec.resources.volumeGroupConfigs.[N].lvmConfig.lvType
    optional    string    body    **Definition**: LVM write mode.
    **Range**:
    - **linear**: Linear mode.
    - **striped**: Striped mode in which multiple disks are used to form a strip to improve disk performance.
  --spec.resources.volumeGroupConfigs.[N].lvmConfig.path
    optional    string    body    **Definition**: Disk mount path. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
    **Range**: N/A.
  --spec.resources.volumeGroupConfigs.[N].types.[N]
    optional    array<string>    body    **Definition**: Storage type. Options:
    - **volume**: Cloud hard disk. When **dataVolumes** is specified, the default value is used.
    - **local**: Local disk. This parameter must be specified when a local disk is used.
  --spec.resources.volumeGroupConfigs.[N].volumeGroup
    optional    string    body    **Definition**: Disk group name. Index of the volume group in the dataVolumes.
    **Range**: N/A.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreateNodePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreateNodePool --skeleton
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
        "os": {
          "modelarts/auto": {
            "renew": "string"
          },
          "modelarts/billing": {
            "mode": "string"
          },
          "modelarts/order": {
            "id": "string"
          },
          "modelarts/period": {
            "num": "string",
            "type": "string"
          },
          "modelarts/promotion": {
            "info": "string"
          },
          "modelarts/service": {
            "console": {
              "url": "string"
            }
          }
        }
      },
      "name": "string"
    },
    "spec": {
      "resources": {
        "azs": [
          {
            "az": "az1",
            "count": 1
          }
        ],
        "count": 0,
        "creatingStep": {
          "step": 0,
          "type": "string"
        },
        "dataVolumes": [
          {
            "count": 0,
            "extendParams": {
              "volumeGroup": "string"
            },
            "size": "string",
            "volumeType": "string"
          }
        ],
        "extendParams": {
          "XParameterPlaneSubnet": "string",
          "dockerBaseSize": "string",
          "labelPolicyOnExistingNodes": "string",
          "nodePoolName": "string",
          "postInstall": "string",
          "runtime": "string",
          "tagPolicyOnExistingNodes": "string",
          "taintPolicyOnExistingNodes": "string"
        },
        "flavor": "string",
        "labels": {
          "{*}": "value"
        },
        "maxCount": 0,
        "network": {
          "securityGroups": [
            {}
          ],
          "subnet": "string",
          "vpc": "string"
        },
        "nodePool": "string",
        "os": {
          "autoMatch": "string",
          "imageId": "string",
          "imageType": "string",
          "name": "string"
        },
        "rootVolume": {
          "size": "string",
          "volumeType": "string"
        },
        "tags": [
          {
            "key": "string",
            "value": "string"
          }
        ],
        "taints": [
          {
            "effect": "string",
            "key": "string",
            "value": "string"
          }
        ],
        "volumeGroupConfigs": [
          {
            "dockerThinPool": 0,
            "lvmConfig": {
              "lvType": "string",
              "path": "string"
            },
            "types": [
              {}
            ],
            "volumeGroup": "string"
          }
        ]
      }
    }
  },
  "path": {
    "pool_name": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreateNodePool --cli-profile=profileName --cli-jsonInput=request.json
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
    string    **Definition**: Node pool type.
    **Range**:
    - **NodePool**: node pool
  metadata.name
    string    **Definition**: Node pool name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/billing.mode
    string    **Definition**: Billing mode.
    **Constraints**: N/A
    **Range**:
    - **0**: pay-per-use
    - **1**: yearly/monthly
    **Default Value**: N/A
  metadata.annotations.os.modelarts/period.num
    string    **Definition**: Subscription period on a yearly/monthly basis, for example, **2**. This parameter is mandatory when the billing mode is yearly/monthly.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/period.type
    string    **Definition**: Subscription type on a yearly/monthly basis. This parameter is mandatory when the billing mode is yearly/monthly.
    **Constraints**: N/A
    **Range**:
    - **2**: month
    - **3**: year
    - **4**: hour
    **Default Value**: N/A
  metadata.annotations.os.modelarts/auto.renew
    string    **Definition**: Specifies whether to automatically renew the subscription.
    **Constraints**: N/A
    **Range**:
    - **0**: auto-renewal disabled
    - **1**: auto-renewal enabled
    **Default Value**: **0**
  metadata.annotations.os.modelarts/promotion.info
    string    **Definition**: Discount selected on the operations platform.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/service.console.url
    string    **Definition**: URL of the page displayed after the subscription order is paid.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/order.id
    string    **Definition**: Order ID, which is mandatory for creating a yearly/monthly resource or changing the billing mode.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "kind": "NodePool",
  "metadata": {
    "annotations": {},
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
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
