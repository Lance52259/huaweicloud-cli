# ShowTrainingJobLogsFromAom

This API is used to obtain the real-time running logs of a specified training job task on ModelArts.
This API applies to the following scenario: When you need to view the running logs of a specific training task for troubleshooting or monitoring the training progress, you can use this API to obtain the log content. Before using this API, ensure that you have obtained the training job ID and task ID, and have the permission to view logs. After the query is complete, the platform returns the log content, start and end line numbers, and other information. If the training job ID or task ID does not exist, the task has not generated logs, or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/logs/{{task_id}}`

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
  --base_line
    optional    string    query    **Definition**: Baseline line number for log query, used for pagination.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A (query from the latest logs).
  --lines
    optional    integer    query    **Definition**: Number of returned log lines.
    **Constraints**: N/A
    **Range**: 1 to 500.
    **Default Value**: 50.
  --order
    optional    string    query    **Definition**: Log sorting mode.
    **Constraints**: N/A
    **Range**: The enumerated values are as follows:
    - asc: ascending (from old to new)
    - desc: descending (from new to old)
    **Default Value**: desc.
```

## Examples

1. Run `hcloud ModelArts ShowTrainingJobLogsFromAom --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowTrainingJobLogsFromAom --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value",
    "task_id": "value",
    "training_job_id": "value"
  },
  "query": {
    "base_line": "value",
    "lines": 1,
    "order": "value"
  }
}
```

```bash
hcloud ModelArts ShowTrainingJobLogsFromAom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  start_line
    string    **Definition**: Start line number of the returned logs.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  end_line
    string    **Definition**: End line number of the returned logs.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  lines
    integer    **Definition**: Number of returned log lines.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
  content
    string    **Definition**: Log content.
    **Constraints**: N/A
    **Range**: N/A
    **Default Value**: N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": "[ModelArts Service Log][INFO][2021/05/18 14:28:14,207]:\n  output-handler finalizing due to: [training finished]\n[ModelArts Service Log][INFO][2021/05/18 14:28:14,207]:\n  output-handler finalized",
  "end_line": "173",
  "lines": 50,
  "start_line": "123"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
