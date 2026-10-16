# ShowFtMetrics

Query fine-tuning training job metrics, such as training loss.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-metrics`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
```

## Examples

```bash
hcloud ModelArts ShowFtMetrics --cli-profile=profileName --project_id=value --training_job_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  loss
    object    Training loss information
  eval_loss
    object    Evaluation loss information
  training_info
    object    Estimated training duration information
  train_process
    number    Training progress information
  data.format_version
    string    Fixed value "1.0", indicating the data format version
  data.timestamp
    string    File generation time in ISO 8601 format (e.g., 2026-07-18T10:30:00Z)
  data.metrics.[N].name_cn
    string    Chinese name of the metric, such as Training Metrics or Accuracy. Used by the frontend as a legend or column name
  data.metrics.[N].name_en
    string    English name of the metric, such as train_loss or val_accuracy. Used by the frontend as a legend or column name
  data.metrics.[N].des_en
    string    Chinese description of the metric, such as Training Metrics. Used by the frontend for metric interpretation
  data.metrics.[N].des_cn
    string    English description of the metric, such as train loss. Used by the frontend for metric interpretation
  data.metrics.[N].type
    string    Metric chart type. Options include line (line chart), pie (pie chart), table (table), or scalar (single value). Extensible to image and other types
  data.metrics.[N].group
    string    Logical grouping, such as training, validation, or test. Extensible and used for frontend column separation or filtering
  data.metrics.[N].group_by.[N]
    array<string>    Specifies which data point fields are used for grouping to generate multiple series (e.g., ["layer", "feature"])
  data.metrics.[N].x_axis
    string    Explicitly specifies the data point field name to be used as the X axis (e.g., "step", "epoch", "timestamp")
  data.metrics.[N].tags.[N]
    array<string>    Logical tags, such as surface loss. Used for frontend grouping or filtering
  data.metrics.[N].unit
    string    Unit, such as % or samples/sec. For display purposes only
  data.metrics.[N].data
    object    Array of data points, strictly sorted in ascending order by time or step
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "train_process": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "ModelArts.2755",
  "error_msg": "Job not found.",
  "error_solution": "Check whether the training job in the request is valid."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
