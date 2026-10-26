# ShowSwitchableFlavors

This API is used to obtain the available specifications that can be switched during notebook instance creation. 
This API applies to the following scenario: When you want to know the configuration options supported by a notebook instance, you can use this API to query the list of available specifications. Before using this API, ensure that you have logged in to the system and have the permission to create a notebook instance. After this API is called, the system returns the switchable specifications supported by the notebook instance. For example, the memory and CPU. If you do not have the permission to create a notebook instance, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/notebooks/{{id}}/flavors`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    **Definition**: Notebook instance ID. The ID is in the format of a Universally Unique Identifier (UUID). For details about how to obtain the ID, see [[Querying Notebook Instances](https://support.huaweicloud.com/intl/en-us/api-modelarts/ListNotebooks.html#section0)](tag:hk).
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --limit
    optional    integer    query    **Definition**: Number of valid specifications displayed on each page. There is no limit by default.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  --offset
    optional    integer    query    **Definition**: Start offset of the records on each page
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: **0**
  --sort_dir
    optional    string    query    **Definition**: Instance sorting mode.
    **Constraints**: N/A
    **Range**: The value can be:
    - **ASC**: Ascending order
    - **DESC**: Descending order
    
    **Default Value**: **DESC**
  --sort_key
    optional    string    query    **Definition**: Sorting field. Separate multiple fields with commas (,).
    **Constraints**: N/A
    **Range**: The value can contain at most 128 characters. Only letters, digits, hyphens (-), underscores (_), and commas (,) are allowed.
    **Default Value**: N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowSwitchableFlavors --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowSwitchableFlavors --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "id": "value",
    "project_id": "value"
  },
  "query": {
    "limit": 1,
    "offset": 1,
    "sort_dir": "value",
    "sort_key": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowSwitchableFlavors --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current
    integer    **Definition**: Current page number.
    **Range**: Positive integers
  data.[N].arch
    string    **Definition**: Architecture type.
    **Range**:
    - **X86_64**
    - **AARCH64**
  data.[N].ascend.npu
    integer    **Definition**: Number of NPUs.
    **Range**: N/A
  data.[N].ascend.npu_memory
    string    **Definition**: NPU memory.
    **Range**: N/A
  data.[N].ascend.type
    string    **Definition**: NPU type.
    **Range**: N/A
  data.[N].ascend.chip
    integer    **Definition**: Number of NPUs.
    **Range**: N/A
  data.[N].billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  data.[N].billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  data.[N].category
    string    **Definition**: Processor type.
    **Range**:
    - **CPU**
    - **GPU**
    - [**ASCEND**](tag:hc,hk,fcs_super)
  data.[N].description
    string    **Definition**: Specifications description.
    **Range**: N/A
  data.[N].feature
    string    **Definition**: Instance type.
    **Range**:
    - **DEFAULT**: free CodeLab instance. Each user can create only one.
    - **NOTEBOOK**: billed instance.
  data.[N].free
    boolean    **Definition**: Whether free specifications are used.
    **Range**: Boolean
    - **true**: free specifications
    - **false**: non-free specifications
  data.[N].gpu.gpu
    integer    Number of GPUs.
  data.[N].gpu.gpu_memory
    string    **Definition**: GPU memory.
    **Range**: N/A
  data.[N].gpu.type
    string    **Definition**: GPU type.
    **Range**: N/A
  data.[N].id
    string    **Definition**: Specification ID.
    **Range**: N/A
  data.[N].memory
    integer    **Definition**: Memory size.
    **Range**: N/A
  data.[N].name
    string    **Definition**: Specification name.
    **Range**: N/A
  data.[N].sold_out
    boolean    **Definition**: Whether resources are sufficient.
    **Range**: Boolean
    - **true**: Resources are insufficient.
    - **false**: Resources are sufficient.
  data.[N].storages.[N]
    array<string>    **Definition**: Storage type supported by the specification. **Range**:
    - EFS
    - EVS
  data.[N].vcpus
    integer    **Definition**: Number of CPU cores.
    **Range**: N/A
  data.[N].evs_max_size
    string    **Definition**: Maximum size (GB) of EVS storage that can be created.
    **Range**: N/A
  data.[N].evs_sku_code
    string    **Definition**: SKU code of EVS storage.
    **Range**: N/A
  data.[N].grow_support_type
    string    **Definition**: Site type.
    **Range**: The value can be:
    - **COMMON**: supported on both the Chinese mainland and International sites
    - **NATIONAL**: supported only on the Chinese mainland site
    - **INTERNATIONAL**: supported only on the International site
    - **NONE**: supported on neither the Chinese mainland nor International sites
  pages
    integer    **Definition**: Total number of pages.
    **Range**: Positive integers
  size
    integer    **Definition**: Number of records on each page
    **Range**: Positive integers
  total
    integer    **Definition**: Total number of records.
    **Range**: Non-negative integers
  flavors.[N].arch
    string    **Definition**: Architecture type.
    **Range**:
    - **X86_64**
    - **AARCH64**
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
    - [**ASCEND**](tag:hc,hk,fcs_super)
  flavors.[N].description
    string    **Definition**: Specifications description.
    **Range**: N/A
  flavors.[N].feature
    string    **Definition**: Instance type.
    **Range**:
    - **DEFAULT**: free CodeLab instance. Each user can create only one.
    - **NOTEBOOK**: billed instance.
  flavors.[N].free
    boolean    **Definition**: Whether free specifications are used.
    **Range**: Boolean
    - **true**: free specifications
    - **false**: non-free specifications
  flavors.[N].gpu.gpu
    integer    Number of GPUs.
  flavors.[N].gpu.gpu_memory
    string    **Definition**: GPU memory.
    **Range**: N/A
  flavors.[N].gpu.type
    string    **Definition**: GPU type.
    **Range**: N/A
  flavors.[N].id
    string    **Definition**: Specification ID.
    **Range**: N/A
  flavors.[N].memory
    integer    **Definition**: Memory size.
    **Range**: N/A
  flavors.[N].name
    string    **Definition**: Specification name.
    **Range**: N/A
  flavors.[N].sold_out
    boolean    **Definition**: Whether resources are sufficient.
    **Range**: Boolean
    - **true**: Resources are insufficient.
    - **false**: Resources are sufficient.
  flavors.[N].storages.[N]
    array<string>    **Definition**: Storage type supported by the specification. **Range**:
    - EFS
    - EVS
  flavors.[N].vcpus
    integer    **Definition**: Number of CPU cores.
    **Range**: N/A
  flavors.[N].evs_max_size
    string    **Definition**: Maximum size (GB) of EVS storage that can be created.
    **Range**: N/A
  flavors.[N].evs_sku_code
    string    **Definition**: SKU code of EVS storage.
    **Range**: N/A
  flavors.[N].grow_support_type
    string    **Definition**: Site type.
    **Range**: The value can be:
    - **COMMON**: supported on both the Chinese mainland and International sites
    - **NATIONAL**: supported only on the Chinese mainland site
    - **INTERNATIONAL**: supported only on the International site
    - **NONE**: supported on neither the Chinese mainland nor International sites
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current": 1,
  "data": [
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 2,
        "npu_memory": "32",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.xlarge",
        "unit_num": 2
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.2",
      "memory": 201326592,
      "name": "Ascend: 2*Ascend snt9|CPU: 48vCPUs 192GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 48
    },
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 8,
        "npu_memory": "128",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.8xlarge",
        "unit_num": 1
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.8",
      "memory": 805306368,
      "name": "Ascend: 8*Ascend snt9|CPU: 192vCPUs 768GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 192
    }
  ],
  "flavors": [
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 2,
        "npu_memory": "32",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.xlarge",
        "unit_num": 2
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.2",
      "memory": 201326592,
      "name": "Ascend: 2*Ascend snt9|CPU: 48vCPUs 192GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 48
    },
    {
      "arch": "aarch64",
      "ascend": {
        "npu": 8,
        "npu_memory": "128",
        "type": "ascend-snt9"
      },
      "billing": {
        "code": "modelarts.kat1.8xlarge",
        "unit_num": 1
      },
      "category": "ASCEND",
      "description": "The Ascend specification is suitable for deep learning code running and debugging",
      "feature": "NOTEBOOK",
      "free": false,
      "id": "modelarts.bm.snt9.xlarge.8",
      "memory": 805306368,
      "name": "Ascend: 8*Ascend snt9|CPU: 192vCPUs 768GB",
      "sold_out": false,
      "storages": [
        "EFS"
      ],
      "vcpus": 192
    }
  ],
  "pages": 1,
  "size": 2,
  "total": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
