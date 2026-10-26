# ListAuthoringClusters

This API is used to obtain details about all notebook resource pool instances associated with a user. This API is used when you need to select a resource pool when creating a notebook instance. Before using this API, ensure that you have registered and logged in to the system and have the permission to view resource pool instances. After the API is called, the API returns a list of detailed information about all resource pool instances, including the instance name, status, and node specifications. If you have not logged in to the system, do not have the required permission to access the resource pool, or an internal error occurs in the system, the API returns an error message, for example, unauthorized access, service unavailable, or internal error.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/authoring/clusters`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --type
    required    string    query    **Definition**: Resource pool type.
    **Constraints**: N/A
    **Range**
    - **MANAGED**: public pool
    - **DEDICATED**: dedicated pool
    
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**: Number of instances displayed on each page.
    **Constraints**: N/A
    **Range**: greater than or equal to 0.
    **Default Value**: **1000**
  --offset
    optional    integer    query    **Definition**: Offset of data records.
    **Constraints**: N/A
    **Range**: greater than or equal to 0.
    **Default Value**: **0**
  --scope
    optional    string    query    **Definition**: Job type.
    **Constraints**: N/A
    **Range**: The value can be:
    - **NOTEBOOK**: development environment
    - **TRAIN**: training job
    - **INFER**: inference job
    
    **Default Value**: **NOTEBOOK**
  --workspace_id
    optional    string    query    **Definition**: Workspace ID. [For details about how to obtain the ID, see [Querying the Workspace List](ListWorkspace.xml).](tag:hc).
    **Constraints**: There must be a workspace in use.
    **Range**: N/A
    **Default Value**: **0**
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListAuthoringClusters --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListAuthoringClusters --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "scope": "value",
    "type": "value",
    "workspace_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListAuthoringClusters --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers.
  data.[N].logic_cluster_id
    string    **Definition**: Logical resource pool ID.
    **Range**: N/A
  data.[N].status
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
  data.[N].pool_id
    string    **Definition**: Resource pool ID.
    **Range**: N/A
  data.[N].type
    string    **Definition**: Resource pool type.
    **Range**:
    - **MANAGED**: public pool
    - **DEDICATED**: dedicated pool
  data.[N].resource_categories
    string    **Definition**: Resource type.
    **Range**:
    - **GPU**
    - **CPU**
    - **ASCEND**
  data.[N].workspace_id
    string    **Definition**: Workspace ID. For details about how to obtain the value, see [[Obtaining Workspaces](ListWorkspace.xml)](tag:hc,hk). If no workspace is created, the default value is **0**. If a workspace is created and used, use the actual value.
    **Range**: N/A
  data.[N].create_at
    string    **Definition**: UTC time when the instance is created, accurate to millisecond.
    **Range**: N/A
  data.[N].update_at
    string    **Definition**: Time (UTC) when the instance was last updated, accurate to millisecond.
    **Range**: N/A
  data.[N].project_id
    string    **Definition**: Project ID. For details, see [Obtaining a Project ID and Name](modelarts_03_0147.xml).
    **Range**: N/A.
  data.[N].domain_id
    string    **Definition**: Account ID.
    **Range**: N/A
  data.[N].flavors.[N].arch
    string    **Definition**: Hardware architecture type.
    **Range**:
    - **x86_64**: x86 architecture
    - **aarch64**: Arm architecture
  data.[N].flavors.[N].billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  data.[N].flavors.[N].billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  data.[N].flavors.[N].category
    string    **Definition**: Processor type.
    **Range**:
    - **CPU**
    - **GPU**
    - **ASCEND**
  data.[N].flavors.[N].description
    string    **Definition**: Flavor description.
    **Range**: N/A
  data.[N].flavors.[N].evs_max_size
    string    **Definition**: Maximum size (GB) of EVS storage that can be created.
    **Range**: N/A
  data.[N].flavors.[N].evs_sku_code
    string    **Definition**: SKU code of EVS storage.
    **Range**: N/A
  data.[N].flavors.[N].feature
    string    **Definition**: Flavor type.
    **Range**:
    - **DEFAULT**: CodeLab
    - **NOTEBOOK**: notebook
  data.[N].flavors.[N].free
    boolean    **Definition**: Indicates whether a free flavor is used.
    **Range**: Boolean
    - **true**: free flavor.
    - **false**: non-free flavor.
  data.[N].flavors.[N].grow_support_type
    string    **Definition**: Site type.
    **Range**:
    - **COMMON**: supported on both the Chinese mainland and International sites
    - **NATIONAL**: supported only on the Chinese mainland site
    - **INTERNATIONAL**: supported only on the International site
    - **NONE**: supported on neither the Chinese mainland nor International sites
  data.[N].flavors.[N].id
    string    **Definition**: Flavor ID.
    **Range**: N/A
  data.[N].flavors.[N].memory
    string    **Definition**: Memory size.
    **Range**: N/A
  data.[N].flavors.[N].name
    string    **Definition**: Flavor name.
    **Range**: N/A
  data.[N].flavors.[N].sold_out
    boolean    **Definition**: Indicates whether the flavor is sold out.
    **Range**: Boolean
    - **true**: The flavor is sold out.
    - **false**: The flavor is not sold out.
  data.[N].flavors.[N].storages.[N]
    array<string>    **Definition**: Storage type supported by the flavor.
    **Range**:
    - **EVS**
    - **OBS**: Object Storage Service
    - **OBSFS**: parallel file system
    - **EFS**: SFS Turbo
  data.[N].flavors.[N].vcpus
    integer    **Definition**: Number of CPU cores.
    **Range**: N/A
  data.[N].flavors.[N].gpu.type
    string    **Definition**: GPU type.
    **Range**: N/A
  data.[N].flavors.[N].gpu.gpu
    number    **Definition**: Number of GPUs.
    **Range**: N/A
  data.[N].flavors.[N].gpu.gpu_memory
    string    **Definition**: GPU memory.
    **Range**: N/A
  data.[N].flavors.[N].ascend.npu
    integer    **Definition**: Number of NPUs.
    **Range**: N/A
  data.[N].flavors.[N].ascend.npu_memory
    string    **Definition**: NPU memory.
    **Range**: N/A
  data.[N].flavors.[N].ascend.type
    string    **Definition**: NPU type.
    **Range**: N/A
  data.[N].flavors.[N].ascend.chip
    integer    **Definition**: Number of NPUs.
    **Range**: N/A
  data.[N].flavors.[N].support_eni
    boolean    **Definition**: Specifies whether ENI attachment is supported.
  data.[N].is_allow_root
    boolean    **Definition**: Specifies whether the resource pool permits starting instances with root user access.
  pages
    integer    **Definition**: Total number of pages.
    **Range**: Positive integers.
  size
    integer    **Definition**: Number of records on each page.
    **Range**: Positive integers.
  total
    integer    **Definition**: Total number of records.
    **Range**: Non-negative integers.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 0,
  "data": [
    {
      "create_at": 1737690370131,
      "domain_id": "06024304b180d5090fbac00141b6cae0",
      "flavors": [
        {
          "arch": "x86_64",
          "billing": {
            "code": "modelarts.vm.cpu.2u",
            "unit_num": 1
          },
          "category": "CPU",
          "description": "General-purpose Intel CPU flavor, ideal for rapid data exploration and experiments.",
          "evs_max_size": "4096",
          "evs_sku_code": "modelarts.storage.evs.ssd",
          "feature": "NOTEBOOK",
          "free": false,
          "grow_support_type": "INTERNATIONAL",
          "id": "modelarts.vm.cpu.2u",
          "memory": 8388608,
          "name": "CPU: 2 vCPUs 8GB",
          "sold_out": false,
          "storages": [
            "EFS_DEDICATED",
            "OBS",
            "OBSFS",
            "EVS"
          ],
          "support_eni": true,
          "vcpus": 2
        },
        {
          "arch": "x86_64",
          "billing": {
            "code": "modelarts.vm.cpu.4u",
            "unit_num": 1
          },
          "category": "CPU",
          "description": "General-purpose Intel CPU flavor, ideal for rapid data exploration and experiments.",
          "evs_max_size": "4096",
          "evs_sku_code": "modelarts.storage.evs.ssd",
          "feature": "NOTEBOOK",
          "free": false,
          "grow_support_type": "COMMON",
          "id": "modelarts.vm.cpu.4u",
          "memory": 16777216,
          "name": "CPU: 4 vCPUs 16GB",
          "sold_out": false,
          "storages": [
            "EFS_DEDICATED",
            "OBS",
            "OBSFS",
            "EVS"
          ],
          "support_eni": true,
          "vcpus": 4
        },
        {
          "arch": "x86_64",
          "billing": {
            "code": "modelarts.vm.cpu.8u.2xlarge.predefined",
            "unit_num": 1
          },
          "category": "CPU",
          "description": "General computing-plus Intel CPU flavors, ideal for compute-intensive applications.",
          "evs_max_size": "4096",
          "evs_sku_code": "modelarts.storage.evs.ssd",
          "feature": "NOTEBOOK",
          "free": false,
          "grow_support_type": "NONE",
          "id": "modelarts.vm.cpu.8u.2xlarge.predefined",
          "memory": 33554432,
          "name": "CPU: 8 vCPUs 32GB",
          "sold_out": false,
          "storages": [
            "EFS_DEDICATED",
            "OBS",
            "OBSFS",
            "EVS"
          ],
          "support_eni": true,
          "vcpus": 8
        }
      ],
      "logic_cluster_id": "e393b479-bd29-4131-9d89-e8f5d98ea16c",
      "pool_id": "pool-traintest-memarts-06024304be00d5092fbdc0013d201342",
      "project_id": "06024304be00d5092fbdc0013d201342",
      "resource_categories": [
        "CPU"
      ],
      "status": "ACTIVE",
      "type": "DEDICATED",
      "update_at": 1752722684027,
      "workspace_id": "0"
    }
  ],
  "pages": 1,
  "size": 200,
  "total": 40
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
