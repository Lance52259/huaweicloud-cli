# ShowTrainingJobLogsFromAom

This API is used to obtain the real-time running logs of a specified training job task on ModelArts.
This API applies to the following scenario: When you need to view the running logs of a specific training task for troubleshooting or monitoring the training progress, you can use this API to obtain the log content. Before using this API, ensure that you have obtained the training job ID and task ID, and have the permission to view logs. After the query is complete, the platform returns the log content, start and end line numbers, and other information. If the training job ID or task ID does not exist, the task has not generated logs, or you do not have the operation permission, the API will return an error message.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/logs/{{task_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ShowTrainingJobLogsFromAom --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ShowTrainingJobLogsFromAom --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ShowTrainingJobLogsFromAom --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
