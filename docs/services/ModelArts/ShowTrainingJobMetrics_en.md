# ShowTrainingJobMetrics

This API is used to query the running metrics of a specified task in a training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/metrics/{{task_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_id
    required    string    path    Name of a training job. You can obtain the value from the **status.tasks** field in the training job details.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowTrainingJobMetrics --cli-profile=profileName --project_id=value --task_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  metrics.[N].metric
    string    Running metric. The options are as follows:
    - **cpuUsage**: CPU usage
    - **memUsage**: physical memory usage
    - **gpuUtil**: GPU usage
    - **gpuMemUsage**: GPU memory usage
    - **npuUtil**: NPU usage
    - **npuMemUsage**: NPU memory usage
  metrics.[N].value.[N]
    array<number>    Value of a running metric. An average value is collected every minute.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "metrics": [
    {
      "metric": "cpuUsage",
      "value": [
        -1,
        -1,
        2.43,
        4.524,
        6.714,
        12.422,
        9.214,
        5.36,
        7.5,
        10.088,
        8.975,
        11.423,
        11.548,
        14.563,
        16.833
      ]
    },
    {
      "metric": "memUsage",
      "value": [
        -1,
        -1,
        0.04,
        0.521,
        1.652,
        4.252,
        6.433,
        7.384,
        7.982,
        8.718,
        9.365,
        9.881,
        10.192,
        9.994,
        9.005
      ]
    },
    {
      "metric": "gpuUtil",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    },
    {
      "metric": "gpuMemUsage",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    },
    {
      "metric": "npuUtil",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    },
    {
      "metric": "npuMemUsage",
      "value": [
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1,
        -1
      ]
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
