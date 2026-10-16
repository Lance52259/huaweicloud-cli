# ShowTrainingJobFlavors

This API is used to obtain the public flavors supported by a training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-job-flavors`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --flavor_type
    optional    string    query    This API is used to obtain training job flavors. If this parameter is not specified, all flavors will be obtained. Options:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
```

## Examples

```bash
hcloud ModelArts ShowTrainingJobFlavors --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number of resource flavors of a training job.
  flavors.[N].pool_id
    string    **Parameter Description**: ID of the resource pool selected for a training job.
    **Value Range**: N/A
  flavors.[N].flavor_id
    string    ID of the resource flavor.
  flavors.[N].flavor_name
    string    Name of the resource flavor.
  flavors.[N].support_engines
    string    **Parameter Description**: List of training engines supported by this flavor (in JSON array string format).
    **Constraints**: N/A
    **Value Range**: N/A
    **Default Value**: N/A
  flavors.[N].support_groups
    string    **Parameter Description**: List of user groups supported by this flavor. If this parameter is left empty, the default value is `public`.
    **Constraints**: N/A
    **Value Range**: N/A
    **Default Value**: `public`
  flavors.[N].max_num
    integer    Maximum number of nodes for a resource flavor.
  flavors.[N].flavor_type
    string    Resource flavor type. Options:
    - **CPU**
    - **GPU**
    - [**Ascend**](tag:hc,hk,fcs_super)
  flavors.[N].billing.code
    string    **Definition**: Billing code.
    **Range**: N/A
  flavors.[N].billing.unit_num
    integer    **Definition**: Billing unit.
    **Range**: N/A
  flavors.[N].flavor_info.max_num
    integer    Maximum number of nodes that can be selected. The value **1** indicates that the distributed mode is not supported.
  flavors.[N].flavor_info.cpu.arch
    string    CPU architecture.
  flavors.[N].flavor_info.cpu.core_num
    integer    Number of cores.
  flavors.[N].flavor_info.gpu.unit_num
    integer    Number of GPUs.
  flavors.[N].flavor_info.gpu.product_name
    string    Product name.
  flavors.[N].flavor_info.gpu.memory
    string    Memory.
  flavors.[N].flavor_info.npu.unit_num
    string    Number of NPUs.
  flavors.[N].flavor_info.npu.product_name
    string    Product name.
  flavors.[N].flavor_info.npu.memory
    string    Memory.
  flavors.[N].flavor_info.memory.size
    integer    Memory size.
  flavors.[N].flavor_info.memory.unit
    string    Number of memory units.
  flavors.[N].flavor_info.disk.size
    integer    Disk size.
  flavors.[N].flavor_info.disk.unit
    string    Unit of the disk size.
  flavors.[N].attributes.{*}
    string    Other specification attributes.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "flavors": [
    {
      "billing": {
        "code": "modelarts.vm.cpu.2u",
        "unit_num": 1
      },
      "flavor_id": "modelarts.vm.cpu.2u",
      "flavor_info": {
        "cpu": {
          "arch": "x86",
          "core_num": 2
        },
        "disk": {
          "size": 50,
          "unit": "GB"
        },
        "max_num": 1,
        "memory": {
          "size": 8,
          "unit": "GB"
        }
      },
      "flavor_name": "Computing CPU(2U) instance",
      "flavor_type": "CPU"
    },
    {
      "billing": {
        "code": "modelarts.vm.cpu.8u",
        "unit_num": 1
      },
      "flavor_id": "modelarts.vm.cpu.8u",
      "flavor_info": {
        "cpu": {
          "arch": "x86",
          "core_num": 8
        },
        "disk": {
          "size": 50,
          "unit": "GB"
        },
        "max_num": 16,
        "memory": {
          "size": 32,
          "unit": "GB"
        }
      },
      "flavor_name": "Computing CPU(8U) instance",
      "flavor_type": "CPU"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
