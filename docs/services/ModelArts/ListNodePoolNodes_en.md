# ListNodePoolNodes

This API is used to obtain details about all nodes in a specified node pool. This API is used when you need to obtain the details about a node pool, such as the node status, resource usage, or resource management. Before using this API, ensure that the node pool exists and you have the permission to access the node pool. After the API is called, the system returns the node list of the node pool, including the node ID, name, status, IP address, and resource usage. If the node pool does not exist, the user does not have the permission to access the node pool, or the node pool is unavailable, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/pools/{{pool_name}}/nodepools/{{nodepool_name}}/nodes`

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

Run `hcloud ModelArts ListNodePoolNodes --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListNodePoolNodes --skeleton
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
hcloud ModelArts ListNodePoolNodes --cli-profile=profileName --cli-jsonInput=request.json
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
    - **NodeList**: nodes
  metadata.continue
    string    **Definition**: Offset parameter of the pagination query.
    **Range**: The value is obtained from the **metadata.continue** field in the response to the last pagination query. An empty value indicates no offset.
  metadata.remainingItemCount
    integer    **Definition**: Number of remaining resources in a pagination query.
    **Default Value**: N/A
  items.[N].apiVersion
    string    **Definition**: API version of the resource.
    **Range**:
    - **v2**: The current resource version is v2.
  items.[N].kind
    string    **Definition**: Resource type.
    **Range**:
    - **Node**: node
  items.[N].metadata.name
    string    **Definition**: Node name.
    **Range**: N/A
  items.[N].metadata.creationTimestamp
    string    **Definition**: Creation time.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/cluster
    string    **Definition**: Name of the cluster where the node is located.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/elastic.quota
    string    **Definition**: Logical pool bound to the node.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/nodepool
    string    **Definition**: ID of the node pool where the node is located.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/batch.uid
    string    **Definition**: Batch creation ID.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/batch.name
    string    **Definition**: Batch creation name.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/batch.type
    string    **Definition**: Batch creation type.
    **Range**
    - **hyperinstance**: supernode
  items.[N].metadata.labels.os.modelarts.node/batch.count
    string    **Definition**: Number of nodes created in batches.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/spod.id
    string    **Definition**: HPS supernode ID. Nodes with the same value belong to the same rack (for A5) or the same supernode (for A3).
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts/resource.id
    string    **Definition**: Node resource ID.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts/tenant.domain.id
    string    **Definition**: Tenant ID of a node, which records the tenant account under which the node is created.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts/tenant.project.id
    string    **Definition**: Project ID of a node, which records the project under which the node is created.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts/billing.status
    string    **Definition**: Node billing status.
    **Range**
    - **0**: normal
    - **1**: frozen
    - **2**: deleted or terminated
  items.[N].metadata.labels.os.modelarts.node/volcano.scheduler.cabinet-exclusive
    string    **Definition**: Whether the node is exclusively occupied by a full-rack job. If yes, tha tag exists and its value is the ID of the exclusive training job.
    **Range**: N/A
  items.[N].metadata.labels.cce.kubectl.kubernetes.io/cabinet
    string    **Definition**: IP address of the TOR switch where the node is located. Use hyphens (-) to separate multiple IP addresses of TOR switches.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/underlying.instance.id
    string    **Definition**: Instance ID of the underlying resources of the node, for example, the ECS instance ID of the supernode.
    **Range**: N/A
  items.[N].metadata.labels.os.modelarts.node/ha.redundant.enabled
    string    **Definition**: Whether HA redundancy is enabled for the node.
    **Range**
    - **true**: enabled
    - **false**: disabled
  items.[N].metadata.labels.os.modelarts.node/nodepoolname
    string    **Definition**: Name of the node pool where the node is located. The value can contain 2 to 50 characters and must start with a lowercase letter. It cannot end with a hyphen (-) or **-default**. Only lowercase letters, hyphens (-), and digits are allowed.
    **Range**: N/A
  items.[N].metadata.annotations.os.modelarts/npu-topology-placement
    string    **Definition**: Topology of the NPU resource usage. The value is a 16-bit binary number, where the first bit from the right indicates PU 1. **1** indicates occupied, and **0** indicates idle. For example, if PUs 1 and 15 are occupied in a 16-PU server, the value is **0100000000000001**. If PUs 1 and 7 are occupied in an 8-PU server, the returned value is **0000000001000001**.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  items.[N].spec.flavor
    string    **Definition**: ID of node resource specifications.
    **Range**: N/A.
  items.[N].spec.os.name
    string    **Definition**: OS name and version, for example, EulorOS 2.5. This parameter can be left blank when a private image is specified.
    **Range**: N/A.
  items.[N].spec.os.imageId
    string    **Definition**: OS image ID.
    **Range**: N/A.
  items.[N].spec.os.imageType
    string    **Definition**: OS image type. This parameter must be specified when a private image is set. By default, the preset image is used. You do not need to specify this field.
    **Range**:
    - **private**: private images
    - "": The preset image is used.
  items.[N].spec.os.autoMatch
    string    **Definition**: Automatic OS image matching configuration. If this parameter is set, the optimal image is automatically selected, and this parameter is automatically cleared.
    **Range**: OS name and version, for example, EulorOS 2.5.
  items.[N].spec.hostNetwork.vpc
    string    - **Definition**: VPC ID.
    **Range**: N/A.
  items.[N].spec.hostNetwork.subnet
    string    **Definition**: Subnet ID.
    **Range**: N/A.
  items.[N].spec.hostNetwork.securityGroups.[N]
    array<string>    **Definition**: Security group ID set.
  items.[N].spec.rootVolume.volumeType
    string    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
      - **SSD**: Ultra-high I/O disk
      - **GPSSD**: General-purpose SSD
  items.[N].spec.rootVolume.size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  items.[N].spec.rootVolume.count
    integer    **Definition**: Number of disks. If this parameter is not specified, the default value **1** is used.
    **Range**: N/A.
  items.[N].spec.dataVolumes.[N].volumeType
    string    **Definition**: Disk type.[ For details, see Disk Types and Performance.](tag:hc).
    **Range**:
      - **SSD**: Ultra-high I/O disk
      - **GPSSD**: General-purpose SSD
  items.[N].spec.dataVolumes.[N].size
    string    **Definition**: Disk size, in GiB.
    **Range**: N/A.
  items.[N].spec.dataVolumes.[N].count
    integer    **Definition**: Number of disks. If this parameter is not specified, the default value **1** is used.
    **Range**: N/A.
  items.[N].spec.extendParams.dockerBaseSize
    string    **Definition**: Container image space of a node.
    **Range**:
    - **Specified**: The default value of dockerBaseSize ranges from **50** to **500**. However, the actual value is restricted by the container data disk size of the node.
    - **Unlimited**: *dockerBaseSize=\"0\, indicating that the container image space is not limited.
  items.[N].spec.extendParams.postInstall
    string    **Definition**: Post-installation script. The entered value must be encoded using Base64.
    **Range**: N/A.
  items.[N].spec.extendParams.runtime
    string    **Definition**: Container runtime.
    **Range**:
    - **docker**: Container runtime. It is the most commonly used container engine, which is used to create and manage container instances based on container images.
    - **containerd**: Industrial-grade container runtime. It focuses on container lifecycle management and is one of the core components at the bottom layer of Docker. It can also be deployed independently.
  items.[N].spec.extendParams.labelPolicyOnExistingNodes
    string    **Definition**: Kubernetes label update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  items.[N].spec.extendParams.taintPolicyOnExistingNodes
    string    **Definition**: Kubernetes taint update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  items.[N].spec.extendParams.tagPolicyOnExistingNodes
    string    **Definition**: Resource tag update policy of existing nodes. If the value is empty, the existing nodes are updated by default.
    **Range**:
    - **refresh**: Update.
    - **ignore**: Do not update.
  items.[N].spec.extendParams.XParameterPlaneSubnet
    string    **Definition**: Subnet ID used for data transmission on the parameter plane between physical clusters. The value cannot be the same as the node subnet or container subnet.
    **Range**: N/A.
  items.[N].spec.extendParams.nodePoolName
    string    **Definition**: Name of the node pool specified by you. The value is a string of 2 to 50 characters, consisting of lowercase letters, hyphens (-), and digits. It must start with a lowercase letter and cannot end with a hyphen (-) or **-default**.
    **Range**: N/A.
  items.[N].status.phase
    string    **Definition**: Status of a node.
    **Range**:
    - **Available**: The node is available.
    - **Creating**: The node is being created.
    - **Deleting**: The node is being deleted.
    - **Abnormal**: The node is abnormal.
    - **Checking**: The node is performing a self-check.
  items.[N].status.az
    string    **Definition**: AZ where a node is located.
    **Range**: N/A
  items.[N].status.privateIp
    string    **Definition**: IP address of a node.
    **Range**: N/A
  items.[N].status.resources.cpu
    string    **Definition**: Number of CPU cores on a node.
    **Range**: N/A
  items.[N].status.resources.memory
    string    **Definition**: Memory size of a node, in GiB.
    **Range**: N/A
  items.[N].status.resources.nvidia.com/gpu
    string    **Definition**: Number of GPUs on a node.
    **Range**: N/A
  items.[N].status.resources.huawei.com/ascend-snt3
    string    **Definition**: Number of snt3 NPUs on a node.
    **Range**: N/A
  items.[N].status.resources.huawei.com/ascend-snt9
    string    **Definition**: Number of snt9 NPUs on a node.
    **Range**: N/A
  items.[N].status.availableResources.cpu
    string    **Definition**: Number of CPU cores on a node.
    **Range**: N/A
  items.[N].status.availableResources.memory
    string    **Definition**: Memory size of a node, in GiB.
    **Range**: N/A
  items.[N].status.availableResources.nvidia.com/gpu
    string    **Definition**: Number of GPUs on a node.
    **Range**: N/A
  items.[N].status.availableResources.huawei.com/ascend-snt3
    string    **Definition**: Number of snt3 NPUs on a node.
    **Range**: N/A
  items.[N].status.availableResources.huawei.com/ascend-snt9
    string    **Definition**: Number of snt9 NPUs on a node.
    **Range**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "apiVersion": "v2",
      "kind": "Node",
      "metadata": {
        "creationTimestamp": "2024-01-29T09:28:26Z",
        "name": "node-dly-4"
      },
      "spec": {
        "flavor": "modelarts.vm.2u4g.dcc"
      },
      "status": {
        "az": "cn-north-7c",
        "phase": "Available",
        "privateIp": "192.168.1.132",
        "resources": {
          "cpu": "1930m",
          "memory": "1912Mi"
        }
      }
    }
  ],
  "kind": "NodeList",
  "metadata": {}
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
