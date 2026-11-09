# ListPools

This API is used to obtain information about resource pools created in the system. This API is used when you need to query the resource pool list recorded in the system when monitoring resource pool status, planning resources, managing resource allocation, or auditing. Before using this API, ensure that you have the required permission and the resource pool exists in the system. After the query, the API returns the resource pool list, including the resource pool ID, name, type, status, and resource quota. If you do not have the required permission, the resource pools do not exist in the system, or the query parameter is incorrect, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --labelSelector
    optional    string    query    **Definition**: Resource pool tag filtering
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --status
    optional    string    query    **Definition**: Resource pool status
    **Constraints**: N/A
    **Range**: The options are as follows:
    - **created**: The resource pool is successfully created.
    - **failed**: The resource pool failed to be created. The failure record is retained for three days.
    - **creating**: The resource pool is being created.
    **Default Value**: N/A
  --workspaceId
    optional    string    query    **Definition**: Workspace ID. [For details, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc,hk)
    If no workspaces are available, the default value is **0**. If a workspace is created and used, use the actual value.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

```bash
hcloud ModelArts ListPools --cli-profile=profileName --project_id=value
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
    - **PoolList**: Resource pool list.
  items.[N].apiVersion
    string    **Definition**: API version of the resource.
    **Range**:
    - **v2**: The current resource version is v2.
  items.[N].kind
    string    **Definition**: Resource type.
    **Range**:
    - **Pool**: resource pool
  items.[N].metadata.name
    string    **Definition**: Resource pool ID.
    **Range**: N/A
  items.[N].metadata.creationTimestamp
    string    **Definition**: Time when a resource pool is created. For example, **2025-11-01T03:49:41Z**.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts/name
    string    **Definition**: Displayed name of a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/workspace.id
    string    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).] (tag:hc,hk)
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
  items.[N].metadata.labels.os.modelarts/node.prefix
    string    **Definition**: Custom node prefix. This parameter is optional.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/resource.id
    string    **Definition**: Resource ID used for resource pool billing.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/tenant.domain.id
    string    **Definition**: ID of the tenant to which a resource pool belongs.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/tenant.project.id
    string    **Definition**: ID of the tenant project that a resource pool belongs to.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/enterprise.project.id
    string    **Definition**: ID of the enterprise project that a resource pool belongs to.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts.pool/biz
    string    **Definition**: Business type of a resource pool. The value can be **public** or **private**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/create-from
    string    **Definition**: Source of a resource pool, for example, **admin-console**, indicating that the resource pool is created by the administrator on the ModelArts console.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/nobilling
    string    **Definition**: Indicates whether the resource pool is charged.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/order.name
    string    **Definition**: Last order job record associated with the resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.labels.os.modelarts/region
    string    **Definition**: Region where the resource pool is located.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/description
    string    **Definition**: Resource pool description.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/billing.mode
    string    **Definition**: Billing mode.
    **Constraints**: N/A
    **Range**:
    - **0**: pay-per-use
    - **1**: yearly/monthly
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/period.num
    string    **Definition**: Subscription period of a yearly/monthly resource pool.
    **Constraints**: This parameter is used together with the **os.modelarts/period.type** field.
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/period.type
    string    **Definition**: Subscription type of a yearly/monthly resource pool.
    **Constraints**: This parameter is used together with the **os.modelarts/period.num** field.
    **Range**:
    - **2**: monthly
    - **3**: yearly
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/auto.renew
    string    **Definition**: Auto-renewal status of a yearly/monthly resource pool.
    **Constraints**: N/A
    **Range**:
    - **0**: Auto-renewal is disabled.
    - **1**: Auto-renewal is enabled.
    **Default Value**: **0**
  items.[N].metadata.annotations.os.modelarts/promotion.info
    string    **Definition**: Discount information selected when a yearly/monthly resource pool is purchased.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/service.console.url
    string    **Definition**: URL to which you are redirected after the order of a yearly/monthly resource pool is paid.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/order.id
    string    **Definition**: Order ID transferred when a yearly/monthly resource pool is purchased.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/flavor.resource.ids
    string    **Definition**: Resource ID of the resource specifications in a yearly/monthly resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/tms.tags
    string    **Definition**: Resource tags of a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts.pool/scheduler.queue.strategy
    string    **Definition**: Policy of the resource pool scheduling queue, which is used to define task scheduling rules.
    **Range**: The value can be **FIFO**, **Range**, **Step**, or **Rank**.
  items.[N].metadata.annotations.os.modelarts.pool/scheduler.queue.strategy.config
    string    **Definition**: Scheduling policy configuration of the resource pool.
    **Constraints**: This parameter is only valid when the scheduling policy is **Step** or **Rank**.
    **Range**: A user-defined JSON string. Examples:
    - Step: {"step_config":{"timeout":300}}
    - Rank: {"rank_config":[{"max_priority":3,"min_priority":3,"rank_strategy":"Step","step_config":{"timeout":300}},{"max_priority":2,"min_priority":1,"rank_strategy":"Range"}]}
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts.pool/subpools.count
    string    **Definition**: Number of logical subpools in a resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts/tenant.domain.name
    string    **Definition**: Tenant account of the resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].metadata.annotations.os.modelarts.pool/scope.external.dependency.train
    string    **Definition**: External dependency ID of the training job.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].spec.type
    string    **Definition**: Resource pool type.
    **Constraints**: N/A
    **Range**:
    - **Dedicate**: physical resource pool, which uses a separate network and supports network connection, custom drivers, and custom job types.
    - **Logical**: logical resource pool. There is no independent network and network connectivity is not supported. Logical resource pools can be created and scaled faster than physical resource pools.
    **Default Value**: N/A
  items.[N].spec.scope.[N]
    array<string>    **Definition**: Job types supported by a resource pool.
  items.[N].spec.resources.[N].flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  items.[N].spec.resources.[N].count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  items.[N].spec.resources.[N].maxCount
    integer    Elastic resource amount of the resource specifications. The value must be the same as that of **count** in the physical pool.
  items.[N].spec.resources.[N].azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  items.[N].spec.resources.[N].azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  items.[N].spec.resources.[N].extendParams.dockerBaseSize
    string    **Definition**: Container engine space of a node created in a resource pool. The value **0** indicates that the size is not limited.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].spec.resources.[N].extendParams.volumeGroup
    string    Disk group name.
  items.[N].spec.resources.[N].extendParams.runtime
    string    Model runtime environment.
  items.[N].spec.resources.[N].os.name
    string    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  items.[N].spec.resources.[N].os.imageId
    string    **Definition**: OS image ID.
    **Range**: N/A.
  items.[N].spec.resources.[N].os.imageType
    string    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  items.[N].spec.resources.[N].os.autoMatch
    string    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  items.[N].spec.resources.[N].dataVolumes.volumeType
    string    Disk type.[ For details, see Disk Types and Performance.](tag:hc). Options:
    - **SSD**: ultra-high I/O disk
    - **GPSSD**: general-purpose SSD
    - **SAS**: high I/O disk
  items.[N].spec.resources.[N].dataVolumes.size
    string    Disk size, in GiB.
  items.[N].spec.resources.[N].dataVolumes.count
    string    Number of disks.
  items.[N].spec.resources.[N].dataVolumes.extendParams.billing
    string    Indicates whether the storage instance is billed. If this parameter is left blank, the storage instance is not billed. This field cannot be specified or modified by users.
  items.[N].spec.resources.[N].dataVolumes.extendParams.volumeGroup
    string    Name of a disk group, which is used to divide storage space. Options: 
    - **vgpaas**: container disk.
    - **default**: common data disk, which is mounted in default mode.
    - **vguser{num}**: common data disk, which is mounted to a specified path. The group name varies depending on the path, for example, **vguser1** and **vguser2**.
    - **vg-everest-localvolume-persistent**: common data disk, which is used as the persistent storage volume.
    - **vg-everest-localvolume-ephemeral**: common data disk, which is used as a temporary storage volume.
  items.[N].spec.resources.[N].volumeGroupConfigs.volumeGroup
    string    Disk group name. Index of the volume group in the dataVolumes.
  items.[N].spec.resources.[N].volumeGroupConfigs.dockerThinPool
    integer    Percentage of container disks to data disks on nodes in a resource pool. This parameter can be specified only when **volumeGroup** is **vgpaas** (container disk).
  items.[N].spec.resources.[N].volumeGroupConfigs.lvmConfig.lvType
    string    LVM write mode. Options:
    - **linear**: linear mode.
    - **striped**: striped mode in which multiple disks are used to form a strip to improve disk performance.
  items.[N].spec.containernetwork.mode
    string    Container network model. Options:
    **overlay_l2**: an overlay_l2 network (container tunnel network) built for containers by using OpenVSwitch (OVS).
    - **vpc-router**: an underlay_l2 network built for containers by using IPvlan and custom VPC routes.
    - **eni**: Cloud Native Network 2.0. This model deeply integrates the native ENI capability of VPC, uses the VPC CIDR block to allocate container addresses, and supports passthrough networking. You can use this model when creating a CCE Turbo cluster.
  items.[N].spec.network.name
    string    **Definition**: Network ID.
    **Range**: N/A
  items.[N].spec.jobFlavors.[N]
    array<string>    **Definition**: Job specifications supported by a resource pool. The value is the job specification name.
  items.[N].spec.driver.gpuVersion
    string    **Definition**: Default GPU driver version of a resource pool. This parameter is only valid when the physical resource pool contains GPU specifications.
    **Range**: N/A
  items.[N].spec.driver.npuVersion
    string    **Definition**: Default NPU driver version of a resource pool. This parameter is only valid when the physical resource pool contains NPU specifications.
    **Range**: N/A
  items.[N].spec.driver.updateStrategy
    string    **Definition**: Driver upgrade policy of a resource pool.
    **Range**:
    - **force**: forcible upgrade. The node drivers are upgraded immediately, which may affect jobs running on the node.
    - **idle**: secure upgrade. The drivers are upgraded when no job is running on the node.
  items.[N].spec.controlMode
    integer    **Definition**: Restriction status of a resource pool. Multiple statuses are allowed. For example, **9** indicates that it is frozen and changing its billing mode to yearly/monthly is restricted.
    **Range**:
    - **0**: not restricted
    - **1**: Changing to the yearly/monthly billing is restricted.
    - **2**: Modifying specifications is restricted.
    - **4**: The service is restricted.
    - **8**: The resource pool is frozen.
    - **16**: The resource pool is frozen by the public security department (cannot be unsubscribed).
  items.[N].status.phase
    string    **Definition**: Resource pool status.
    **Range**:
    - **Creating**: The resource pool is being created.
    - **Running**: The resource pool is running.
    - **Abnormal**: The resource pool is abnormal.
    - **Deleting**: The resource pool is being deleted.
    - **Error**: An error occurred in the resource pool.
  items.[N].status.message
    string    **Definition**: Prompt information about the resource pool status.
    **Range**: N/A
  items.[N].status.resources.creating.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  items.[N].status.resources.creating.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  items.[N].status.resources.creating.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  items.[N].status.resources.creating.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  items.[N].status.resources.creating.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  items.[N].status.resources.creating.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  items.[N].status.resources.available.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  items.[N].status.resources.available.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  items.[N].status.resources.available.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  items.[N].status.resources.available.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  items.[N].status.resources.available.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  items.[N].status.resources.available.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  items.[N].status.resources.abnormal.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  items.[N].status.resources.abnormal.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  items.[N].status.resources.abnormal.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  items.[N].status.resources.abnormal.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  items.[N].status.resources.abnormal.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  items.[N].status.resources.abnormal.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  items.[N].status.resources.deleting.flavor
    string    **Definition**: Resource flavor ID.
    **Range**: N/A
  items.[N].status.resources.deleting.count
    integer    **Definition**: Number of resource specification instances in a resource pool.
    **Range**: N/A
  items.[N].status.resources.deleting.maxCount
    integer    **Definition**: Number of elastic resource specification instances in a resource pool. The value of this parameter in a physical pool is the same as that of **count**.
    **Range**: N/A
  items.[N].status.resources.deleting.azs.[N].az
    string    **Definition**: AZ name.
    **Range**: N/A
  items.[N].status.resources.deleting.azs.[N].count
    integer    **Definition**: Number of AZ resource instances.
    **Range**: N/A
  items.[N].status.resources.deleting.nodePool
    string    **Definition**: Node pool ID.
    **Range**: N/A
  items.[N].status.scope.[N].scopeType
    string    **Definition**: Service type of the resource pool.
    **Range**:
    - **Train**: training jobs
    - **Infer**: inference jobs
    - **Notebook**: notebook jobs
  items.[N].status.scope.[N].state
    string    **Definition**: Service type status of the resource pool.
    **Range**:
    - **Enabling**: The service is being enabled.
    - **Enabled**: The service has been enabled.
    - **Disabling**: The service is being disabled.
    - **Disabled**: The service has been disabled.
  items.[N].status.driver.gpu.version
    string    **Definition**: Current driver version of a resource pool.
    **Range**: N/A
  items.[N].status.driver.gpu.state
    string    **Definition**: Current driver status of a resource pool.
    **Range**:
    - **Creating**: The driver is being installed.
    - **Upgrading**: The driver is being upgraded.
    - **Running**: The driver is running.
    - **Abnormal**: The driver is abnormal.
  items.[N].status.driver.npu.version
    string    **Definition**: Current driver version of a resource pool.
    **Range**: N/A
  items.[N].status.driver.npu.state
    string    **Definition**: Current driver status of a resource pool.
    **Range**:
    - **Creating**: The driver is being installed.
    - **Upgrading**: The driver is being upgraded.
    - **Running**: The driver is running.
    - **Abnormal**: The driver is abnormal.
  items.[N].status.parent
    string    **Definition**: ID of the parent resource pool to which a resource pool belongs. The physical pool is empty.
    **Range**: N/A
  items.[N].status.root
    string    **Definition**: ID of the root resource pool.
    **Range**: N/A
  items.[N].status.clusters.name
    string    Cluster name.
  items.[N].status.clusters.clusterFlavor
    string    Cluster flavor of a standard pool.
  items.[N].status.clusters.type
    string    Type of the resource pool cluster.
  items.[N].status.clusters.version
    string    Cluster version.
  items.[N].status.clusters.plugins.name
    string    Name of the plugin supported by the cluster.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "apiVersion": "v2",
      "kind": "Pool",
      "metadata": {
        "annotations": {
          "os.modelarts/billing.mode": "0",
          "os.modelarts/description": ""
        },
        "creationTimestamp": "2022-09-16T03:10:40Z",
        "labels": {
          "os.modelarts/name": "auto-pool-os",
          "os.modelarts/resource.id": "maos-auto-pool-os-72w8d",
          "os.modelarts/workspace.id": "0"
        },
        "name": "auto-pool-os-86c13962597848eeb29c5861153a391f"
      },
      "spec": {
        "network": {
          "name": "network-maos-86c13962597848eeb29c5861153a391f"
        },
        "resources": [
          {
            "count": 2,
            "flavor": "modelarts.vm.cpu.4ud"
          }
        ],
        "scope": [
          "Train",
          "Infer"
        ],
        "type": "Dedicate"
      },
      "status": {
        "phase": "Running",
        "resources": {
          "available": [
            {
              "azs": [
                {
                  "az": "cn-north-7c",
                  "count": 2
                }
              ],
              "count": 2,
              "flavor": "modelarts.vm.cpu.4ud"
            }
          ]
        },
        "root": "auto-pool-os-86c13962597848eeb29c5861153a391f",
        "scope": [
          {
            "scopeType": "Train",
            "state": "Enabled"
          },
          {
            "scopeType": "Infer",
            "state": "Enabled"
          }
        ]
      }
    }
  ],
  "kind": "PoolList"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
