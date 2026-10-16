# ShowCluster

This API is used to obtain details about a notebook resource pool. This API is used when you need to query details about a specified cluster when creating a notebook instance job. Before using this API, ensure that the cluster has been managed and you have the required permission. After this API is called, the system returns the instance ID, name, flavor, instance status, and URL for accessing the cluster. If the cluster does not exist, is not managed, or you do not have the access permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/authoring/clusters/{{cluster_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --cluster_id
    required    string    path    **Definition**: ID of the managed cluster.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Examples

```bash
hcloud ModelArts ShowCluster --cli-profile=profileName --project_id=value --cluster_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  logic_cluster_id
    string    **Definition**: Logical resource pool ID.
    **Range**: N/A
  status
    string    **Definition**: Resource pool status.
    **Range**:
    - **PENDING**
    - **INITIALIZING**
    - **INITIALIZE_FAILED**
    - **ACTIVE**
    - **DELETING**
    - **DELETED**
    - **DELETE_FAILED**
    - **MIGRATING**
  pool_id
    string    **Definition**: Resource pool ID.
    **Range**: N/A
  type
    string    **Definition**: Resource pool type.
    **Range**:
    - **MANAGED**: public pool
    - **DEDICATED**: dedicated pool
  resource_categories
    string    **Definition**: Resource type.
    **Range**:
    - **GPU**
    - **CPU**
    - **ASCEND**
  workspace_id
    string    **Definition**: Workspace ID. For details about how to obtain the value, see [[Obtaining Workspaces](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  create_at
    string    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  update_at
    string    **Definition**: Time (UTC) when the instance was last updated, accurate to millisecond.
    **Range**: N/A
  project_id
    string    **Definition**: Project ID. For details, see [Obtaining a Project ID and Name](modelarts_03_0147.xml).
    **Range**: N/A.
  domain_id
    string    **Definition**: Account ID.
    **Range**: N/A
  flavors.[N].arch
    string    **Definition**: Hardware architecture type.
    **Range**:
    - **x86_64**: x86 architecture
    - **aarch64**: Arm architecture
  flavors.[N].billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  flavors.[N].billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  flavors.[N].category
    string    **Definition**: Processor type.
    **Range**:
    - **CPU**
    - **GPU**
    - **ASCEND**
  flavors.[N].description
    string    **Definition**: Flavor description.
    **Range**: N/A
  flavors.[N].evs_max_size
    string    **Definition**: Maximum size (GB) of EVS storage that can be created.
    **Range**: N/A
  flavors.[N].evs_sku_code
    string    **Definition**: SKU code of EVS storage.
    **Range**: N/A
  flavors.[N].feature
    string    **Definition**: Flavor type.
    **Range**:
    - **DEFAULT**: CodeLab
    - **NOTEBOOK**: notebook
  flavors.[N].free
    boolean    **Definition**: Indicates whether a free flavor is used.
    **Range**: Boolean
    - **true**: free flavor.
    - **false**: non-free flavor.
  flavors.[N].grow_support_type
    string    **Definition**: Site type.
    **Range**:
    - **COMMON**: supported on both the Chinese mainland and International sites
    - **NATIONAL**: supported only on the Chinese mainland site
    - **INTERNATIONAL**: supported only on the International site
    - **NONE**: supported on neither the Chinese mainland nor International sites
  flavors.[N].id
    string    **Definition**: Flavor ID.
    **Range**: N/A
  flavors.[N].memory
    string    **Definition**: Memory size.
    **Range**: N/A
  flavors.[N].name
    string    **Definition**: Flavor name.
    **Range**: N/A
  flavors.[N].sold_out
    boolean    **Definition**: Indicates whether the flavor is sold out.
    **Range**: Boolean
    - **true**: The flavor is sold out.
    - **false**: The flavor is not sold out.
  flavors.[N].storages.[N]
    array<string>    **Definition**: Storage type supported by the flavor.
    **Range**:
    - **EVS**
    - **OBS**: Object Storage Service
    - **OBSFS**: parallel file system
    - **EFS**: SFS Turbo
  flavors.[N].vcpus
    integer    **Definition**: Number of CPU cores.
    **Range**: N/A
  flavors.[N].gpu.type
    string    **Definition**: GPU type.
    **Range**: N/A
  flavors.[N].gpu.gpu
    number    **Definition**: Number of GPUs.
    **Range**: N/A
  flavors.[N].gpu.gpu_memory
    string    **Definition**: GPU memory.
    **Range**: N/A
  flavors.[N].ascend.npu
    integer    **Definition**: Number of NPUs.
    **Range**: N/A
  flavors.[N].ascend.npu_memory
    string    **Definition**: NPU memory.
    **Range**: N/A
  flavors.[N].ascend.type
    string    **Definition**: NPU type.
    **Range**: N/A
  flavors.[N].ascend.chip
    integer    **Definition**: Number of NPUs.
    **Range**: N/A
  flavors.[N].support_eni
    boolean    **Definition**: Specifies whether ENI attachment is supported.
  is_allow_root
    boolean    **Definition**: Specifies whether the resource pool permits starting instances with root user access.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "create_at": "string",
  "domain_id": "string",
  "flavors": [
    {
      "arch": "string",
      "ascend": {
        "chip": 1,
        "npu": 1,
        "npu_memory": 16,
        "type": "Ascend-snt9"
      },
      "billing": {
        "code": "modelarts.vm.cpu.obt",
        "unit_num": 1
      },
      "category": "string",
      "description": "string",
      "evs_max_size": "string",
      "evs_sku_code": "string",
      "feature": "string",
      "free": true,
      "gpu": {
        "gpu": 0,
        "gpu_memory": "string",
        "type": "string"
      },
      "grow_support_type": "string",
      "id": "string",
      "memory": "string",
      "name": "string",
      "sold_out": true,
      "storages": [
        "string"
      ],
      "support_eni": true,
      "vcpus": 0
    }
  ],
  "is_allow_root": true,
  "logic_cluster_id": "string",
  "pool_id": "string",
  "project_id": "string",
  "resource_categories": "string",
  "status": "string",
  "type": "string",
  "update_at": "string",
  "workspace_id": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 403)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "string",
  "error_msg": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
