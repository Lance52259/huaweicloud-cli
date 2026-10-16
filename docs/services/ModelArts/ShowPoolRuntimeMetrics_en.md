# ShowPoolRuntimeMetrics

This API is used to obtain the real-time usage of all resource pools in the current project. This API is used when you need to query the real-time usage of resource pools when monitoring resource usage, optimizing resources, planning capacity, or troubleshooting faults. The resource usage includes the usage of CPU, memory, and storage resources. Before using this API, ensure that you have the required permission and there is a running resource pool. After the query, the API returns the real-time usage data of the resource pool, including the usage percentage, resource type, and timestamp. If you do not have the required permission, the resource pool does not exist, or the system cannot obtain the real-time data, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/metrics/runtime/pools`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
```

## Examples

```bash
hcloud ModelArts ShowPoolRuntimeMetrics --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  apiVersion
    string    **Definition**: Resource version.
    **Range**:
    - **os.modelarts.xxxxx/v2**
  kind
    string    **Definition**: Resource type.
    **Range**:
    - PoolMetricsList
  items.[N].table.allocated.value.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.allocated.value.memory
    string    Memory.
  items.[N].table.allocated.value.tnt004
    string    Number of GPUs.
  items.[N].table.allocated.timestamp
    string    UTC time, in the format of yyyy-MM-dd'T'HH:mm:ss'Z'.
  items.[N].table.allocated.window
    string    Statistical interval. 1s indicates 1 second, 1m indicates 1 minute, and 1h indicates 1 hour.
  items.[N].table.capacity.value.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.capacity.value.memory
    string    Memory.
  items.[N].table.capacity.value.tnt004
    string    Number of GPUs.
  items.[N].table.capacity.maxValue.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.capacity.maxValue.memory
    string    Memory.
  items.[N].table.capacity.maxValue.tnt004
    string    Number of GPUs.
  items.[N].table.capacity.allValue.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.capacity.allValue.memory
    string    Memory.
  items.[N].table.capacity.allValue.tnt004
    string    Number of GPUs.
  items.[N].table.capacity.allMaxValue.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.capacity.allMaxValue.memory
    string    Memory.
  items.[N].table.capacity.allMaxValue.tnt004
    string    Number of GPUs.
  items.[N].table.capacity.timestamp
    string    UTC time, in the format of yyyy-MM-dd'T'HH:mm:ss'Z'.
  items.[N].table.capacity.window
    string    Statistical interval. 1s indicates 1 second, 1m indicates 1 minute, and 1h indicates 1 hour.
  items.[N].table.available.value.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.available.value.memory
    string    Memory.
  items.[N].table.available.value.tnt004
    string    Number of GPUs.
  items.[N].table.available.maxValue.cpu
    string    Number of CPUs, that is, number of computing resources.
  items.[N].table.available.maxValue.memory
    string    Memory.
  items.[N].table.available.maxValue.tnt004
    string    Number of GPUs.
  items.[N].table.available.timestamp
    string    UTC time, in the format of yyyy-MM-dd'T'HH:mm:ss'Z'.
  items.[N].table.available.window
    string    Statistics interval. **1s** indicates 1 second, **1m** indicates 1 minute, and **1h** indicates 1 hour.
  items.[N].table.workload.allocated.infer
    integer    Number of model deployment jobs of the old version.
  items.[N].table.workload.allocated.notebook
    integer    Number of development environment jobs.
  items.[N].table.workload.allocated.train
    integer    Number of training jobs.
  items.[N].table.workload.allocated.warmUpTask
    integer    Number of weight warmup jobs.
  items.[N].table.workload.allocated.x-infer
    integer    Number of model deployment jobs.
  items.[N].table.workload.allocated.sum
    integer    Total number of jobs.
  items.[N].table.workload.queue.infer
    integer    Number of model deployment jobs of the old version.
  items.[N].table.workload.queue.notebook
    integer    Number of development environment jobs.
  items.[N].table.workload.queue.train
    integer    Number of training jobs.
  items.[N].table.workload.queue.warmUpTask
    integer    Number of weight warmup jobs.
  items.[N].table.workload.queue.x-infer
    integer    Number of model deployment jobs.
  items.[N].table.workload.queue.sum
    integer    Total number of jobs.
  items.[N].table.workload.timestamp
    string    UTC time, in the format of yyyy-MM-dd'T'HH:mm:ss'Z'.
  items.[N].table.workload.window
    string    Statistics interval. **1s** indicates 1 second, **1m** indicates 1 minute, and **1h** indicates 1 hour.
  items.[N].metadata.name
    string    **Definition**: Name of a resource metric.
    **Range**: N/A
  items.[N].metadata.labels
    object    **Definition**: Tags of a resource metric.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "apiVersion": "v2",
  "items": [
    {
      "metadata": {
        "name": "hougang-rse-pool"
      },
      "table": {
        "allocated": {
          "timestamp": "2022-03-30T07:09:10Z",
          "value": {
            "cpu": 5,
            "memory": "15548Mi",
            "tnt004": "1073m"
          },
          "window": "1m"
        },
        "available": {
          "maxValue": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "timestamp": "2022-03-30T07:09:10Z",
          "value": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "window": "1m"
        },
        "capacity": {
          "maxValue": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "timestamp": "2022-03-30T07:09:10Z",
          "value": {
            "cpu": 16,
            "memory": "64Gi",
            "tnt004": 2
          },
          "window": "1m"
        },
        "workload": {
          "allocated": {
            "infer": 0,
            "notebook": 0,
            "sum": 4,
            "train": 2,
            "warmUpTask": 1,
            "x-infer": 1
          },
          "queue": {
            "infer": 0,
            "notebook": 0,
            "sum": 3,
            "train": 3,
            "warmUpTask": 0,
            "x-infer": 0
          },
          "timestamp": "2022-03-30T07:09:10Z",
          "window": "1m"
        }
      }
    }
  ],
  "kind": "PoolMetricsList"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
