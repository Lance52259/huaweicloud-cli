# ShowServiceUpdateLogs

This API is used to obtain the update logs of a real-time service.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/logs`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID
  --update_time
    optional    number    query    Update time for filtering. This parameter can be used to obtain the update logs of a real-time service. By default, update logs are not filtered.
```

## Examples

```bash
hcloud ModelArts ShowServiceUpdateLogs --cli-profile=profileName --project_id=value --service_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  service_name
    string    Service name
  service_id
    string    Service ID
  logs.[N].update_time
    number    Update time, in milliseconds calculated from 1970.1.1 0:0:0 UTC.
  logs.[N].result
    string    Update result. Options: 
    - **SUCCESS**
    - **FAIL**
    - **RUNNING**
  logs.[N].config.[N].model_id
    string    Common parameters Model ID You can obtain the value by calling the API for querying the AI application list.
  logs.[N].config.[N].model_name
    string    Model name
  logs.[N].config.[N].model_version
    string    Model version
  logs.[N].config.[N].weight
    integer    This parameter is mandatory for the real-time type. Traffic weight allocated to the model. This parameter is mandatory only when infer_type is set to real-time. The sum of multiple weights must be 100. When multiple model versions are configured in a real-time service and different traffic weight ratios are set, ModelArts forwards prediction requests to the corresponding model version instance based on the weight ratio when the prediction API of the service is continuously accessed.
  logs.[N].config.[N].specification
    string    Resource specifications. This parameter is returned when infer_type is set to real-time or edge.
  logs.[N].config.[N].custom_spec.gpu_p4
    number    Number of GPUs, which can be a decimal. The value cannot be smaller than 0, with the third decimal place is rounded off. This parameter is optional and is not used by default.
  logs.[N].config.[N].custom_spec.memory
    integer    Memory in MB, which must be an integer
  logs.[N].config.[N].custom_spec.cpu
    number    Number of CPU cores, which can be a decimal. The value cannot be smaller than 0.01, with the third decimal place is rounded off.
  logs.[N].config.[N].custom_spec.ascend_a310
    integer    Number of Ascend chips. This parameter is optional and is not used by default. Either this parameter or **gpu** is configured.
  logs.[N].config.[N].envs.{*}
    string    Environment variable key-value pair required for running a model
  logs.[N].config.[N].cluster_id
    string    ID of a dedicated resource pool
  logs.[N].config.[N].instance_count
    integer    Number of instances deployed in a model. This parameter is returned when infer_type is set to real-time.
  logs.[N].success_num
    number    Number of nodes that are successfully operated. This parameter is returned when **infer_type** is set to **edge**.
  logs.[N].failed_num
    number    Number of nodes that fail to be operated. This parameter is returned when **infer_type** is set to **edge**.
  logs.[N].result_detail.[N].result
    boolean    Operation result. **true** indicates that the operation is successful, and **false** indicates that the operation failed.
  logs.[N].result_detail.[N].node_name
    string    Name of an edge node
  logs.[N].result_detail.[N].operation
    string    Operation. Options: 
    - **deploy**
    - **delete**
  logs.[N].result_detail.[N].node_id
    string    Edge node ID You can obtain the value after creating an edge node on IEF.
  logs.[N].cluster_id
    string    ID of a dedicated resource pool
  logs.[N].extend_config.[N]
    array<string>    Personalized configuration
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "logs": [
    {
      "config": [
        {
          "instance_count": 1,
          "model_id": "0e07b41b-173e-42db-8c16-8e1b44cc0d44",
          "model_name": "minst",
          "model_version": "0.0.1",
          "specification": "modelarts.vm.cpu.2u",
          "weight": 100
        }
      ],
      "result": "SUCCESS",
      "update_time": 1574770228888
    }
  ],
  "service_id": "195c1f2d-136d-40af-a0f3-db5717d2634a",
  "service_name": "mnist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
