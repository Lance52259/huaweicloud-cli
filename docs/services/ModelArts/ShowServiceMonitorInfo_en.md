# ShowServiceMonitorInfo

This API is used to obtain service monitoring information.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v1/{{project_id}}/services/{{service_id}}/monitor`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --service_id
    required    string    path    Service ID
  --node_id
    optional    string    query    ID of the edge node to be obtained. This parameter is available only when **infer_type** is set to **edge**. By default, all nodes are obtained.
```

## Examples

```bash
hcloud ModelArts ShowServiceMonitorInfo --cli-profile=profileName --project_id=value --service_id=value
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
  monitors.[N].failed_times
    integer    Number of times that a model instance fails to be called. This parameter is available for real-time services.
  monitors.[N].model_version
    string    Model version, which is available for real-time services
  monitors.[N].cpu_memory_total
    integer    Total memory, in MB
  monitors.[N].gpu_usage
    number    Number of used GPUs
  monitors.[N].node_name
    string    Node name, which is available for edge services
  monitors.[N].gpu_total
    number    Total number of GPUs
  monitors.[N].model_id
    string    Model ID, which is available for real-time services
  monitors.[N].invocation_times
    integer    Number of times that a model instance is called. This parameter is available for real-time services.
  monitors.[N].cpu_core_usage
    number    Number of used CPU cores
  monitors.[N].cpu_core_total
    number    Total number of CPU cores
  monitors.[N].model_name
    string    Model name, which is available for real-time services
  monitors.[N].cpu_memory_usage
    integer    Used memory, in MB
  monitors.[N].node_id
    string    Edge node ID, which is available for edge services
  monitors.[N].model_running_instance_count
    integer    Number of running model instances
  monitors.[N].model_instance_count
    integer    Number of model instances
  monitors.[N].gpu_memory_total
    number    Total GPU memory, in MB.
  monitors.[N].gpu_memory_usage
    number    Used GPU memory, in MB.
  monitors.[N].npu_total
    number    Total number of NPUs.
  monitors.[N].npu_usage
    number    Number of used NPUs.
  monitors.[N].npu_memory_total
    number    Total NPU memory, in MB.
  monitors.[N].npu_memory_usage
    number    Used NPU memory, in MB.
  service_running_instance_count
    integer    Number of running service instances
  service_instance_count
    integer    Number of service instances
  req_count_per_min
    integer    Total number of service calls in the last minute
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "monitors": [
    {
      "cpu_core_total": 4,
      "cpu_core_usage": 2.4,
      "cpu_memory_total": 8192,
      "cpu_memory_usage": 2011,
      "failed_times": 1,
      "gpu_total": 1,
      "gpu_usage": 0.6,
      "invocation_times": 50,
      "model_id": "0e07b41b-173e-42db-8c16-8e1b44cc0d44",
      "model_name": "minst",
      "model_version": "1.0.0"
    }
  ],
  "service_id": "195c1f2d-136d-40af-a0f3-db5717d2634a",
  "service_name": "mnist"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
