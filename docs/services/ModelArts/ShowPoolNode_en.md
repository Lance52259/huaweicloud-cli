# ShowPoolNode

This API is used to obtain details about a single node in a specified resource pool. It is used when you need to view the node resource allocation and details such as the node type, status, configuration parameters, and associated services. Before using this API, ensure that the target resource pool exists and you have sufficient permissions to view it. In addition, you need to provide a valid resource pool ID as the input parameter. After this API is called, the system returns data of a single node in the resource pool. If the resource pool does not exist, the user permission is insufficient, or the input parameters are invalid, an error message, for example, "404 Resource pool not found" or "403 Permission denied", is returned.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/nodes/{{node_name}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --node_name
    required    string    path    **Definition**: Node name. To obtain the value, see the **metadata.name** field in the node details.
    **Constraints**: N/A **Range**: N/A
    **Default Value**: N/A
  --pool_name
    required    string    path    **Definition**: Resource pool ID. To obtain the value, see the **metadata.name** field in the resource pool details.
    **Constraints*: The value can contain 36 to 63 characters. It must start with a lowercase letter and cannot end with a hyphen (-). Digits and hyphens (-) are allowed.
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowPoolNode --cli-profile=profileName --project_id=value --node_name=value --pool_name=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
    - **Node**: node
  metadata.name
    string    **Definition**: Node name.
    **Range**: N/A
  metadata.creationTimestamp
    string    **Definition**: Creation time.
    **Range**: N/A
  metadata.labels.os.modelarts.node/cluster
    string    **Definition**: Name of the cluster where the node is located.
    **Range**: N/A
  metadata.labels.os.modelarts.node/elastic.quota
    string    **Definition**: Logical pool bound to the node.
    **Range**: N/A
  metadata.labels.os.modelarts.node/nodepool
    string    **Definition**: ID of the node pool where the node is located.
    **Range**: N/A
  metadata.labels.os.modelarts.node/batch.uid
    string    **Definition**: Batch creation ID.
    **Range**: N/A
  metadata.labels.os.modelarts.node/batch.name
    string    **Definition**: Batch creation name.
    **Range**: N/A
  metadata.labels.os.modelarts.node/batch.type
    string    **Definition**: Batch creation type.
    **Range**
    - **hyperinstance**: supernode
  metadata.labels.os.modelarts.node/batch.count
    string    **Definition**: Number of nodes created in batches.
    **Range**: N/A
  metadata.labels.os.modelarts.node/spod.id
    string    **Definition**: HPS supernode ID. Nodes with the same value belong to the same rack (for A5) or the same supernode (for A3).
    **Range**: N/A
  metadata.labels.os.modelarts/resource.id
    string    **Definition**: Node resource ID.
    **Range**: N/A
  metadata.labels.os.modelarts/tenant.domain.id
    string    **Definition**: Tenant ID of a node, which records the tenant account under which the node is created.
    **Range**: N/A
  metadata.labels.os.modelarts/tenant.project.id
    string    **Definition**: Project ID of a node, which records the project under which the node is created.
    **Range**: N/A
  metadata.labels.os.modelarts/billing.status
    string    **Definition**: Node billing status.
    **Range**
    - **0**: normal
    - **1**: frozen
    - **2**: deleted or terminated
  metadata.labels.os.modelarts.node/volcano.scheduler.cabinet-exclusive
    string    **Definition**: Whether the node is exclusively occupied by a full-rack job. If yes, tha tag exists and its value is the ID of the exclusive training job.
    **Range**: N/A
  metadata.labels.cce.kubectl.kubernetes.io/cabinet
    string    **Definition**: IP address of the TOR switch where the node is located. Use hyphens (-) to separate multiple IP addresses of TOR switches.
    **Range**: N/A
  metadata.labels.os.modelarts.node/underlying.instance.id
    string    **Definition**: Instance ID of the underlying resources of the node, for example, the ECS instance ID of the supernode.
    **Range**: N/A
  metadata.labels.os.modelarts.node/ha.redundant.enabled
    string    **Definition**: Whether HA redundancy is enabled for the node.
    **Range**
    - **true**: enabled
    - **false**: disabled
  metadata.labels.os.modelarts.node/nodepoolname
    string    **Definition**: Name of the node pool where the node is located. The value can contain 2 to 50 characters and must start with a lowercase letter. It cannot end with a hyphen (-) or **-default**. Only lowercase letters, hyphens (-), and digits are allowed.
    **Range**: N/A
  metadata.annotations.os.modelarts/npu-topology-placement
    string    **Definition**: Topology of the NPU resource usage. The value is a 16-bit binary number, where the first bit from the right indicates PU 1. **1** indicates occupied, and **0** indicates idle. For example, if PUs 1 and 15 are occupied in a 16-PU server, the value is **0100000000000001**. If PUs 1 and 7 are occupied in an 8-PU server, the returned value is **0000000001000001**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  spec.flavor
    string    **Definition**: ID of node resource specifications.
    **Range**: N/A.
  spec.os.name
    string    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  spec.os.imageId
    string    **Definition**: OS image ID.
    **Range**: N/A.
  spec.os.imageType
    string    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  spec.os.autoMatch
    string    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  spec.hostNetwork.vpc
    string    - **Definition**: VPC ID.
    **Range**: N/A.
  spec.hostNetwork.subnet
    string    **Definition**: Subnet ID.
    **Range**: N/A.
  spec.hostNetwork.securityGroups.[N]
    array<string>    **Definition**: Security group ID set.
  spec.rootVolume.volumeType
    string    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
      - **SSD**: Ultra-high I/O disk
      - **GPSSD**: General-purpose SSD
  spec.rootVolume.size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  spec.rootVolume.count
    integer    **Definition**: Number of disks. If this parameter is not specified, the default value **1** is used.
    **Range**: N/A.
  spec.dataVolumes.[N].volumeType
    string    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
      - **SSD**: Ultra-high I/O disk
      - **GPSSD**: General-purpose SSD
  spec.dataVolumes.[N].size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  spec.dataVolumes.[N].count
    integer    **Definition**: Number of disks. If this parameter is not specified, the default value **1** is used.
    **Range**: N/A.
  spec.extendParams.dockerBaseSize
    string    **Definition**: Container image space of a node.
    **Range**:
    - **Specified**: The default value of dockerBaseSize ranges from **50** to **500**. However, the actual value is restricted by the container data disk size of the node.
    - **Unlimited**: *dockerBaseSize=\"0\, indicating that the container image space is not limited.
  spec.extendParams.postInstall
    string    **Definition**: Post-installation script. The entered value must be encoded using Base64.
    **Range**: N/A.
  spec.extendParams.runtime
    string    **Definition**: Container runtime.
    **Range**:
    - **docker**: Container runtime. It is the most commonly used container engine, which is used to create and manage container instances based on container images.
    - **containerd**: Industrial-grade container runtime. It focuses on container lifecycle management and is one of the core components at the bottom layer of Docker. It can also be deployed independently.
  spec.extendParams.labelPolicyOnExistingNodes
    string    **Definition**: Kubernetes label update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  spec.extendParams.taintPolicyOnExistingNodes
    string    **Definition**: Kubernetes taint update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  spec.extendParams.tagPolicyOnExistingNodes
    string    **Definition**: Resource tag update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  spec.extendParams.XParameterPlaneSubnet
    string    **Definition**: Subnet ID used for data transmission on the parameter plane between physical clusters. The value cannot be the same as the node subnet or container subnet.
    **Range**: N/A.
  spec.extendParams.nodePoolName
    string    **Definition**: Name of the node pool specified by you. The value is a string of 2 to 50 characters, consisting of lowercase letters, hyphens (-), and digits. It must start with a lowercase letter and cannot end with a hyphen (-) or **-default**.
    **Range**: N/A.
  status.phase
    string    **Definition**: Status of a node.
    **Range**:
    - **Available**: The node is available.
    - **Creating**: The node is being created.
    - **Deleting**: The node is being deleted.
    - **Abnormal**: The node is abnormal.
    - **Checking**: The node is performing a self-check.
  status.az
    string    **Definition**: AZ where a node is located.
    **Range**: N/A
  status.privateIp
    string    **Definition**: IP address of a node.
    **Range**: N/A
  status.resources.cpu
    string    **Definition**: Number of CPU cores on a node.
    **Range**: N/A
  status.resources.memory
    string    **Definition**: Memory size of a node, in GiB.
    **Range**: N/A
  status.resources.nvidia.com/gpu
    string    **Definition**: Number of GPUs on a node.
    **Range**: N/A
  status.resources.huawei.com/ascend-snt3
    string    **Definition**: Number of snt3 NPUs on a node.
    **Range**: N/A
  status.resources.huawei.com/ascend-snt9
    string    **Definition**: Number of snt9 NPUs on a node.
    **Range**: N/A
  status.availableResources.cpu
    string    **Definition**: Number of CPU cores on a node.
    **Range**: N/A
  status.availableResources.memory
    string    **Definition**: Memory size of a node, in GiB.
    **Range**: N/A
  status.availableResources.nvidia.com/gpu
    string    **Definition**: Number of GPUs on a node.
    **Range**: N/A
  status.availableResources.huawei.com/ascend-snt3
    string    **Definition**: Number of snt3 NPUs on a node.
    **Range**: N/A
  status.availableResources.huawei.com/ascend-snt9
    string    **Definition**: Number of snt9 NPUs on a node.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "kind": "Node",
  "metadata": {
    "creationTimestamp": "2022-09-16T05:32:44Z",
    "name": "os-node-created-zlncn"
  },
  "spec": {
    "flavor": "modelarts.vm.cpu.4ud"
  },
  "status": {
    "availableResources": {
      "cpu": "2970m",
      "memory": "4558Mi"
    },
    "az": "xx-xxxx-xx",
    "phase": "Available",
    "privateIp": "192.168.0.1",
    "resources": {
      "cpu": "3920m",
      "memory": "6270Mi"
    }
  }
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
