# CreatePool

This API is used to create a resource pool in the system. This API is used when you need to allocate resources for new services, optimize resource management, or isolate resources. You can use this API to create a resource pool to manage compute, storage, and network resources. Before using this API, ensure that you have the administrator permission and the system has sufficient resources to create resource pools. After the creation, the resource pool will be added to the system and be available for future resource allocation and management. If you do not have the required permission, the system resources are insufficient, or the input parameter is incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-ModelArts-User-ID
    optional    string    header    **Definition**: Tenant ID. If there is a tenant ID, it will be used for workspace authentication.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --apiVersion
    required    string    body    **Definition**: API version.
    **Constraints**: N/A
    **Range**:
    - **v2**
    **Default Value**: N/A
  --kind
    required    string    body    **Definition**: Resource type.
    **Constraints**: N/A
    **Range**:
    - **Pool**: resource pool
    **Default Value**: N/A
  --metadata.labels.os.modelarts/name
    required    string    body    **Definition**: Name of the resource pool specified by you.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts.pool/scheduler.queue.strategy
    optional    string    body    **Definition**: Scheduling algorithm of the resource pool.
    **Constraints**: N/A
    **Range**:
    - **FIFO**: first in, first out (default)
    - **Range**: traversal scheduling
    - **Step**: step-based round-robin scheduling
    - **Rank**: priority-based scheduling
    **Default Value**: **FIFO**
  --metadata.annotations.os.modelarts.pool/scheduler.queue.strategy.config
    optional    string    body    **Definition**: Scheduling policy configuration of the resource pool.
    **Constraints**: This parameter is only valid when the scheduling policy is **Step** or **Rank**.
    **Range**: A user-defined JSON string. Examples:
    - Step: {"step_config":{"timeout":300}}
    - Rank: {"rank_config":[{"max_priority":3,"min_priority":3,"rank_strategy":"Step","step_config":{"timeout":300}},{"max_priority":2,"min_priority":1,"rank_strategy":"Range"}]}
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/auto.pay
    optional    string    body    **Definition**: Specifies whether to automatically pay for the subscription. This parameter is only valid when you purchase a yearly/monthly resource.
    **Constraints**: N/A
    **Range**:
    - **true**: automatic payment
    - **false**: manual payment (default value)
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
  --metadata.annotations.os.modelarts/description
    optional    string    body    **Definition**: Resource pool description.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/order.id
    optional    string    body    **Definition**: Order ID, which is mandatory for creating a yearly/monthly resource pool or changing the billing mode.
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
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/promotion.info
    optional    string    body    **Definition**: Discount selected on CBC.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.annotations.os.modelarts/service.console.url
    optional    string    body    **Definition**: URL of the page displayed after the subscription order is paid.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.labels.os.modelarts/node.prefix
    optional    string    body    **Definition**: Prefix of the node name.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --metadata.labels.os.modelarts/workspace.id
    optional    string    body    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc)
    **Constraints**: N/A
    **Range**: If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Default Value**: N/A
  --spec.driver.gpuVersion
    optional    string    body    **Definition**: Default GPU driver version of a resource pool. This parameter is only valid when the physical resource pool contains GPU specifications.
    **Range**: N/A
  --spec.driver.npuVersion
    optional    string    body    **Definition**: Default NPU driver version of a resource pool. This parameter is only valid when the physical resource pool contains NPU specifications.
    **Range**: N/A
  --spec.driver.updateStrategy
    optional    string    body    **Definition**: Driver upgrade policy of a resource pool.
    **Range**:
    - **force**: forcible upgrade. The node drivers are upgraded immediately, which may affect jobs running on the node.
    - **idle**: secure upgrade. The drivers are upgraded when no job is running on the node.
  --spec.jobFlavors.[N]
    optional    array<string>    body    **Definition**: Job specifications supported by a resource pool, which are specified by the job specification name
    **Constraints**: N/A
  --spec.network.name
    optional    string    body    **Definition**: Network name, which is the value of metadata.name in the network details. When you create a network with a specified name, the system will automatically create subnets for you. By default, the first subnet will be used.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.resources.[N].count
    optional    integer    body    **Definition**: Committed resources of the flavor.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.resources.[N].extendParams.dockerBaseSize
    optional    string    body    **Definition**: Container engine space of a node in a specified resource pool. The value **0** indicates that the size is not limited.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.resources.[N].flavor
    optional    string    body    **Definition**: Resource flavor, for example, **modelarts.vm.gpu.tnt004**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.resources.[N].maxCount
    optional    integer    body    **Definition**: Elastic resources of the flavor. The value must be the same as that of **count** in the physical pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --spec.resources.[N].os.autoMatch
    optional    string    body    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  --spec.resources.[N].os.imageId
    optional    string    body    **Definition**: OS image ID.
    **Range**: N/A.
  --spec.resources.[N].os.imageType
    optional    string    body    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  --spec.resources.[N].os.name
    optional    string    body    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  --spec.scope.[N]
    optional    array<string>    body    **Definition**: Job types supported by a resource pool.
    **Constraints**: N/A
    **Range**: Select at least one type when you create a standard resource pool. All options are supported by physical resource pools. Options:
    - **Train**: training job
    - **Infer**: inference job
    - **Notebook**: notebook job
    **Default Value**: N/A
  --spec.type
    optional    string    body    **Definition**: Resource pool type.
    **Constraints**: N/A
    **Range**:
    - **Dedicate**: physical resource pool, which uses a separate network and supports network connection, custom drivers, and custom job types.
    - **Logical**: logical resource pool. There is no independent network and network connectivity is not supported. Logical resource pools can be created and scaled faster than physical resource pools.
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts CreatePool --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts CreatePool --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "apiVersion": "v2",
    "kind": "Pool",
    "metadata": {
      "annotations": {
        "os": {
          "modelarts": {
            "pool/scheduler": {
              "queue": {
                "strategy": {
                  "config": "string"
                }
              }
            }
          },
          "modelarts/auto": {
            "pay": "string",
            "renew": "string"
          },
          "modelarts/billing": {
            "mode": "string"
          },
          "modelarts/description": "Test Resource Pool",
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
      "labels": {
        "os": {
          "modelarts/name": "pool-01",
          "modelarts/node": {
            "prefix": "string"
          },
          "modelarts/workspace": {
            "id": "ccd05d1a553b4e188ea878e7dcb65e47"
          }
        }
      }
    },
    "spec": {
      "driver": {
        "gpuVersion": "string",
        "npuVersion": "string",
        "updateStrategy": "string"
      },
      "jobFlavors": [
        {}
      ],
      "network": {
        "name": "string"
      },
      "resources": [
        {
          "count": 0,
          "extendParams": {
            "dockerBaseSize": "string"
          },
          "flavor": "string",
          "maxCount": 0,
          "os": {
            "autoMatch": "string",
            "imageId": "string",
            "imageType": "string",
            "name": "string"
          }
        }
      ],
      "scope": [
        {}
      ],
      "type": "Dedicate"
    }
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts CreatePool --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: API version of the resource.
    **Range**:
    - **v2**: The current resource version is v2.
  kind
    string    **Definition**: Resource type.
    **Range**:
    - **Pool**: resource pool
  metadata.name
    string    **Definition**: Resource pool ID.
    **Range**: N/A
  metadata.creationTimestamp
    string    **Definition**: Time when a resource pool is created. For example, **2025-11-01T03:49:41Z**.
    **Range**: N/A
  metadata.labels.os.modelarts/name
    string    **Definition**: Displayed name of a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/workspace.id
    string    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc,hk)
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
  metadata.labels.os.modelarts/node.prefix
    string    **Definition**: Custom node prefix. This parameter is optional.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/resource.id
    string    **Definition**: Resource ID used for resource pool billing.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/tenant.domain.id
    string    **Definition**: ID of the tenant to which a resource pool belongs.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/tenant.project.id
    string    **Definition**: ID of the tenant project that a resource pool belongs to.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/enterprise.project.id
    string    **Definition**: ID of the enterprise project that a resource pool belongs to.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts.pool/biz
    string    **Definition**: Business type of a resource pool. The value can be **public** or **private**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/create-from
    string    **Definition**: Source of a resource pool, for example, **admin-console**, indicating that the resource pool is created by the administrator on the ModelArts console.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/nobilling
    string    **Definition**: Indicates whether the resource pool is charged.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/order.name
    string    **Definition**: Last order job record associated with the resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.labels.os.modelarts/region
    string    **Definition**: Region where the resource pool is located.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/description
    string    **Definition**: Resource pool description.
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
    string    **Definition**: Subscription period of a yearly/monthly resource pool.
    **Constraints**: This parameter is used together with the **os.modelarts/period.type** field.
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/period.type
    string    **Definition**: Subscription type of a yearly/monthly resource pool.
    **Constraints**: This parameter is used together with the **os.modelarts/period.num** field.
    **Range**:
    - **2**: monthly
    - **3**: yearly
    **Default Value**: N/A
  metadata.annotations.os.modelarts/auto.renew
    string    **Definition**: Auto-renewal status of a yearly/monthly resource pool.
    **Constraints**: N/A
    **Range**:
    - **0**: Auto-renewal is disabled.
    - **1**: Auto-renewal is enabled.
    **Default Value**: **0**
  metadata.annotations.os.modelarts/promotion.info
    string    **Definition**: Discount information selected when a yearly/monthly resource pool is purchased.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/service.console.url
    string    **Definition**: URL to which you are redirected after the order of a yearly/monthly resource pool is paid.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/order.id
    string    **Definition**: Order ID transferred when a yearly/monthly resource pool is purchased.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/flavor.resource.ids
    string    **Definition**: Resource ID of the resource specifications in a yearly/monthly resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/tms.tags
    string    **Definition**: Resource tags of a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts.pool/scheduler.queue.strategy
    string    **Definition**: Policy of the resource pool scheduling queue, which is used to define task scheduling rules.
    **Range**: The value can be **FIFO**, **Range**, **Step**, or **Rank**.
  metadata.annotations.os.modelarts.pool/scheduler.queue.strategy.config
    string    **Definition**: Scheduling policy configuration of the resource pool.
    **Constraints**: This parameter is only valid when the scheduling policy is **Step** or **Rank**.
    **Range**: A user-defined JSON string. Examples:
    - Step: {"step_config":{"timeout":300}}
    - Rank: {"rank_config":[{"max_priority":3,"min_priority":3,"rank_strategy":"Step","step_config":{"timeout":300}},{"max_priority":2,"min_priority":1,"rank_strategy":"Range"}]}
    **Default Value**: N/A
  metadata.annotations.os.modelarts.pool/subpools.count
    string    **Definition**: Number of logical subpools in a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts/tenant.domain.name
    string    **Definition**: Tenant account of the resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  metadata.annotations.os.modelarts.pool/scope.external.dependency.train
    string    **Definition**: External dependency ID of the training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  spec.type
    string    **Definition**: Resource pool type.
    **Constraints**: N/A
    **Range**:
    - **Dedicate**: physical resource pool, which uses a separate network and supports network connection, custom drivers, and custom job types.
    - **Logical**: logical resource pool. There is no independent network and network connectivity is not supported. Logical resource pools can be created and scaled faster than physical resource pools.
    **Default Value**: N/A
  spec.scope.[N]
    array<string>    **Definition**: Job types supported by a resource pool.
  spec.resources.[N].flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  spec.resources.[N].count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  spec.resources.[N].maxCount
    integer    Elastic resource amount of the resource specifications. The value must be the same as that of **count** in the physical pool.
  spec.resources.[N].azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  spec.resources.[N].azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  spec.resources.[N].extendParams.dockerBaseSize
    string    **Definition**: Container engine space of a node created in a resource pool. The value **0** indicates that the size is not limited.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  spec.resources.[N].extendParams.volumeGroup
    string    Disk group name.
  spec.resources.[N].extendParams.runtime
    string    Model runtime environment.
  spec.resources.[N].os.name
    string    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  spec.resources.[N].os.imageId
    string    **Definition**: OS image ID.
    **Range**: N/A.
  spec.resources.[N].os.imageType
    string    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  spec.resources.[N].os.autoMatch
    string    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  spec.resources.[N].dataVolumes.volumeType
    string    Disk type.[ For details, see Disk Types and Performance.](tag:hc). Options:
    - **SSD**: ultra-high I/O disk
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O disk
  spec.resources.[N].dataVolumes.size
    string    Disk size, in GiB.
  spec.resources.[N].dataVolumes.count
    string    Number of disks.
  spec.resources.[N].dataVolumes.extendParams.billing
    string    Indicates whether the storage instance is billed. If this parameter is left blank, the storage instance is not billed. This field cannot be specified or modified by users.
  spec.resources.[N].dataVolumes.extendParams.volumeGroup
    string    Name of a disk group, which is used to divide storage space. Options: 
    - **vgpaas**: container disk.
    - **default**: common data disk, which is mounted in default mode.
    - **vguser{num}**: common data disk, which is mounted to a specified path. The group name varies depending on the path, for example, **vguser1** and **vguser2**.
    - **vg-everest-localvolume-persistent**: common data disk, which is used as the persistent storage volume.
    - **vg-everest-localvolume-ephemeral**: common data disk, which is used as a temporary storage volume.
  spec.resources.[N].volumeGroupConfigs.volumeGroup
    string    Disk group name. Index of the volume group in the dataVolumes.
  spec.resources.[N].volumeGroupConfigs.dockerThinPool
    integer    Percentage of container disks to data disks on nodes in a resource pool. This parameter can be specified only when **volumeGroup** is **vgpaas** (container disk).
  spec.resources.[N].volumeGroupConfigs.lvmConfig.lvType
    string    LVM write mode. Options:
    - **linear**: linear mode.
    - **striped**: striped mode in which multiple disks are used to form a strip to improve disk performance.
  spec.containernetwork.mode
    string    Container network model. Options:
    **overlay_l2**: an overlay_l2 network (container tunnel network) built for containers by using OpenVSwitch (OVS).
    - **vpc-router**: an underlay_l2 network built for containers by using IPvlan and custom VPC routes.
    - **eni**: Cloud Native Network 2.0. This model deeply integrates the native ENI capability of VPC, uses the VPC CIDR block to allocate container addresses, and supports passthrough networking. You can use this model when creating a CCE Turbo cluster.
  spec.network.name
    string    **Definition**: Network ID.
    **Range**: N/A
  spec.jobFlavors.[N]
    array<string>    **Definition**: Job specifications supported by a resource pool. The value is the job specification name.
  spec.driver.gpuVersion
    string    **Definition**: Default GPU driver version of a resource pool. This parameter is only valid when the physical resource pool contains GPU specifications.
    **Range**: N/A
  spec.driver.npuVersion
    string    **Definition**: Default NPU driver version of a resource pool. This parameter is only valid when the physical resource pool contains NPU specifications.
    **Range**: N/A
  spec.driver.updateStrategy
    string    **Definition**: Driver upgrade policy of a resource pool.
    **Range**:
    - **force**: forcible upgrade. The node drivers are upgraded immediately, which may affect jobs running on the node.
    - **idle**: secure upgrade. The drivers are upgraded when no job is running on the node.
  spec.controlMode
    integer    **Definition**: Restriction status of a resource pool. Multiple statuses are allowed. For example, **9** indicates that it is frozen and changing its billing mode to yearly/monthly is restricted.
    **Range**:
    - **0**: not restricted
    - **1**: Changing to the yearly/monthly billing is restricted.
    - **2**: Modifying specifications is restricted.
    - **4**: The service is restricted.
    - **8**: The resource pool is frozen.
    - **16**: The resource pool is frozen by the public security department (cannot be unsubscribed).
  status.phase
    string    **Definition**: Resource pool status.
    **Range**:
    - **Creating**: The resource pool is being created.
    - **Running**: The resource pool is running.
    - **Abnormal**: The resource pool is abnormal.
    - **Deleting**: The resource pool is being deleted.
    - **Error**: An error occurred in the resource pool.
  status.message
    string    **Definition**: Prompt information about the resource pool status.
    **Range**: N/A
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
  status.scope.[N].scopeType
    string    **Definition**: Service type of the resource pool.
    **Range**:
    - **Train**: training jobs
    - **Infer**: inference jobs
    - **Notebook**: notebook jobs
  status.scope.[N].state
    string    **Definition**: Service type status of the resource pool.
    **Range**:
    - **Enabling**: The service is being enabled.
    - **Enabled**: The service has been enabled.
    - **Disabling**: The service is being disabled.
    - **Disabled**: The service has been disabled.
  status.driver.gpu.version
    string    **Definition**: Current driver version of a resource pool.
    **Range**: N/A
  status.driver.gpu.state
    string    **Definition**: Current driver status of a resource pool.
    **Range**:
    - **Creating**: The driver is being installed.
    - **Upgrading**: The driver is being upgraded.
    - **Running**: The driver is running.
    - **Abnormal**: The driver is abnormal.
  status.driver.npu.version
    string    **Definition**: Current driver version of a resource pool.
    **Range**: N/A
  status.driver.npu.state
    string    **Definition**: Current driver status of a resource pool.
    **Range**:
    - **Creating**: The driver is being installed.
    - **Upgrading**: The driver is being upgraded.
    - **Running**: The driver is running.
    - **Abnormal**: The driver is abnormal.
  status.parent
    string    **Definition**: ID of the parent resource pool to which a resource pool belongs. The physical pool is empty.
    **Range**: N/A
  status.root
    string    **Definition**: ID of the root resource pool.
    **Range**: N/A
  status.clusters.name
    string    Cluster name.
  status.clusters.clusterFlavor
    string    Cluster flavor of a standard pool.
  status.clusters.type
    string    Type of the resource pool cluster.
  status.clusters.version
    string    Cluster version.
  status.clusters.plugins.name
    string    Name of the plugin supported by the cluster.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "kind": "Pool",
  "metadata": {
    "annotations": {
      "os.modelarts.pool/scheduler.queue.strategy": "string",
      "os.modelarts.pool/scheduler.queue.strategy.config": "string",
      "os.modelarts.pool/scope.external.dependency.train": "string",
      "os.modelarts.pool/subpools.count": "string",
      "os.modelarts/auto.renew": "string",
      "os.modelarts/billing.mode": "string",
      "os.modelarts/description": "Resource pool for testing.",
      "os.modelarts/flavor.resource.ids": "string",
      "os.modelarts/order.id": "string",
      "os.modelarts/period.num": "string",
      "os.modelarts/period.type": "string",
      "os.modelarts/promotion.info": "string",
      "os.modelarts/service.console.url": "string",
      "os.modelarts/tenant.domain.name": "string",
      "os.modelarts/tms.tags": "string"
    },
    "creationTimestamp": "2021-11-01T03:49:41Z",
    "labels": {
      "os.modelarts.pool/biz": "string",
      "os.modelarts/create-from": "string",
      "os.modelarts/enterprise.project.id": "string",
      "os.modelarts/name": "pool-01",
      "os.modelarts/nobilling": "string",
      "os.modelarts/node.prefix": "string",
      "os.modelarts/order.name": "string",
      "os.modelarts/region": "string",
      "os.modelarts/resource.id": "string",
      "os.modelarts/tenant.domain.id": "string",
      "os.modelarts/tenant.project.id": "string",
      "os.modelarts/workspace.id": ""
    },
    "name": "pool-01abcd"
  },
  "spec": {
    "containernetwork": "string",
    "controlMode": 0,
    "driver": {
      "gpuVersion": "string",
      "npuVersion": "string",
      "updateStrategy": "string"
    },
    "jobFlavors": "",
    "network": "string",
    "resources": [
      "string"
    ],
    "scope": "Train",
    "type": "Dedicate"
  },
  "status": {
    "clusters": "string",
    "driver": "string",
    "message": "pool is running",
    "parent": null,
    "phase": "Running",
    "resources": "string",
    "root": null,
    "scope": [
      "string"
    ]
  }
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.50004000",
  "error_msg": "Bad request"
}
```
### Error response example (HTTP 409)

```json
{
  "error_code": "ModelArts.50015000",
  "error_msg": "Pool already exists."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
