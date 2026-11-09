# BatchMigratePoolNodes

This API is used to batch migrate nodes between resource pools. Nodes are migrated from one resource pool to another. Use this API when nodes in a resource pool are unevenly distributed, during cluster maintenance, or for service expansion. It allows you to move specific nodes between resource pools. Make sure the resource pool has at least two nodes and enough resources like IP addresses before migrating them with this API. The API returns an error if the resource pool has only one node, lacks sufficient cluster resources, the node cannot migrate, or you lack operation permissions.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `POST /v2/{{project_id}}/pools/{{pool_name}}/nodes/batch-migrate`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pool_name
    required    string    path    Resource pool name. The value is the same as the **metadata.name** value of the resource pool.
  --fromClusterName
    required    string    body    **Definition**: Name of the source cluster.
    For dedicated compute resources, the value is the source resource pool name and is obtained from the **metadata.name** field of the source resource pool.
    For Lite Clusters, the value is obtained from the **metadata.labels[os.modelarts.node/cluster]** field of the migration node.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --migrateNodeNames.[N]
    required    array<string>    body    Names of the nodes to be migrated.
  --toClusterName
    required    string    body    **Definition**: Name of the target cluster.
    For dedicated compute resources, the value is the target resource pool name and is obtained from the **metadata.name** field of the source resource pool.
    For Lite Clusters, the value is obtained from the **metadata.labels[os.modelarts.node/cluster]** field of the node in the target resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --resourceSpec.creatingStep.step
    optional    integer    body    **Definition**: Step of a supernode.
    **Constraints**: N/A
    **Range**: Only the step contained in the resource specification details is supported.
    **Default Value**: N/A
  --resourceSpec.creatingStep.type
    optional    string    body    **Definition**: Batch creation type.
    **Constraints**: N/A
    **Range**:
    - **hyperinstance**: supernode
    **Default Value**: N/A
  --resourceSpec.dataVolumes.[N].count
    optional    integer    body    **Definition**: Number of disks.
    **Range**: N/A.
  --resourceSpec.dataVolumes.[N].extendParams.volumeGroup
    optional    string    body    **Definition**: Name of a disk group, which is used to divide storage space.
    **Range**:
    - **vgpaas**: container disk.
    - **default**: common data disk, which is mounted in default mode.
    - **vguser**: common data disk, which is mounted to a specified path. The group name varies depending on the path, for example, **vguser1** and **vguser2**.
    - **vg-everest-localvolume-persistent**: common data disk, which is used as the persistent storage volume.
    - **vg-everest-localvolume-ephemeral**: common data disk, which is used as a temporary storage volume.
  --resourceSpec.dataVolumes.[N].size
    optional    string    body    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  --resourceSpec.dataVolumes.[N].volumeType
    optional    string    body    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
    - **SSD**: Ultra-high I/O disk
    - **GPSSD**: General-purpose SSD
    - **SAS**: High I/O disk
  --resourceSpec.extendParams.XParameterPlaneSubnet
    optional    string    body    **Definition**: Subnet ID used for data transmission on the parameter plane between physical clusters. The value cannot be the same as the node subnet or container subnet.
    **Range**: N/A.
  --resourceSpec.extendParams.dockerBaseSize
    optional    string    body    **Definition**: Container image space of a node.
    **Range**:
    - **Specified**: The default value of dockerBaseSize ranges from **50** to **500**. However, the actual value is restricted by the container data disk size of the node.
    - **Unlimited**: *dockerBaseSize=\"0\, indicating that the container image space is not limited.
  --resourceSpec.extendParams.labelPolicyOnExistingNodes
    optional    string    body    **Definition**: Kubernetes label update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  --resourceSpec.extendParams.nodePoolName
    optional    string    body    **Definition**: Name of the node pool specified by you. The value is a string of 2 to 50 characters, consisting of lowercase letters, hyphens (-), and digits. It must start with a lowercase letter and cannot end with a hyphen (-) or **-default**.
    **Range**: N/A.
  --resourceSpec.extendParams.postInstall
    optional    string    body    **Definition**: Post-installation script. The entered value must be encoded using Base64.
    **Range**: N/A.
  --resourceSpec.extendParams.runtime
    optional    string    body    **Definition**: Container runtime.
    **Range**:
    - **docker**: Container runtime. It is the most commonly used container engine, which is used to create and manage container instances based on container images.
    - **containerd**: Industrial-grade container runtime. It focuses on container lifecycle management and is one of the core components at the bottom layer of Docker. It can also be deployed independently.
  --resourceSpec.extendParams.tagPolicyOnExistingNodes
    optional    string    body    **Definition**: Resource tag update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  --resourceSpec.extendParams.taintPolicyOnExistingNodes
    optional    string    body    **Definition**: Kubernetes taint update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  --resourceSpec.flavor
    optional    string    body    Resource flavor name. This parameter is mandatory for cross-resource-pool migration.
  --resourceSpec.labels.{*}
    optional    string    body    Kubernetes label, in the format of a key-value pair. This parameter cannot be specified for a non-privileged pool. This parameter is valid when a node pool is created.
  --resourceSpec.network.securityGroups.[N]
    optional    array<string>    body    **Definition**: Security group ID set.
  --resourceSpec.network.subnet
    optional    string    body    **Definition**: Subnet ID.
    **Range**: N/A.
  --resourceSpec.network.vpc
    optional    string    body    - **Definition**: VPC ID.
    **Range**: N/A.
  --resourceSpec.nodePool
    optional    string    body    Name of the target node pool to which resources are migrated.
  --resourceSpec.rootVolume.size
    optional    string    body    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  --resourceSpec.rootVolume.volumeType
    optional    string    body    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
    - **SSD**: Ultra-high I/O disk
    - **GPSSD**: General-purpose SSD
    - **SAS**: High I/O disk
  --resourceSpec.tags.[N].key
    optional    string    body    **Definition**: Key. The value cannot start with **CCE-** or **__type_baremetal**.
    **Range**: N/A
  --resourceSpec.tags.[N].value
    optional    string    body    Value.
  --resourceSpec.taints.[N].effect
    optional    string    body    Effect.
  --resourceSpec.taints.[N].key
    optional    string    body    **Definition**: Key.
    **Range**: N/A
  --resourceSpec.taints.[N].value
    optional    string    body    Value.
  --resourceSpec.volumeGroupConfigs.[N].dockerThinPool
    optional    integer    body    **Definition**: Percentage of data disks designated as container disks. This parameter can be specified only when **volumeGroup** is **vgpaas** (container disk).
    **Range**: N/A.
  --resourceSpec.volumeGroupConfigs.[N].lvmConfig.lvType
    optional    string    body    **Definition**: LVM write mode.
    **Range**:
    - **linear**: Linear mode.
    - **striped**: Striped mode in which multiple disks are used to form a strip to improve disk performance.
  --resourceSpec.volumeGroupConfigs.[N].lvmConfig.path
    optional    string    body    **Definition**: Disk mount path. This parameter takes effect only in user configuration. The value is an absolute path. Digits, letters, periods (.), hyphens (-), and underscores (_) are allowed.
    **Range**: N/A.
  --resourceSpec.volumeGroupConfigs.[N].types.[N]
    optional    array<string>    body    **Definition**: Storage type. Options:
    - **volume**: Cloud hard disk. When **dataVolumes** is specified, the default value is used.
    - **local**: Local disk. This parameter must be specified when a local disk is used.
  --resourceSpec.volumeGroupConfigs.[N].volumeGroup
    optional    string    body    **Definition**: Disk group name. Index of the volume group in the dataVolumes.
    **Range**: N/A.
  --toPoolName
    optional    string    body    **Definition**: Name of the target resource pool. The value is the **metadata.name** value of the target resource pool.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts BatchMigratePoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts BatchMigratePoolNodes --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "fromClusterName": "cluster-origin",
    "migrateNodeNames": [
      {}
    ],
    "resourceSpec": {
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
      "network": {
        "securityGroups": [
          {}
        ],
        "subnet": "string",
        "vpc": "string"
      },
      "nodePool": "string",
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
    },
    "toClusterName": "cluster-destination",
    "toPoolName": "string"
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
hcloud ModelArts BatchMigratePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  job_id
    string    **Definition**: ID of an asynchronous task.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "job_id": "66798666-6778-443f-9f8a-56c9ea6d719c"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "ModelArts.50015001",
  "error_msg": "pool not found"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
