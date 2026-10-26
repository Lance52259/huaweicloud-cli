# ListFtArtifacts

Query the artifact list of a fine-tuning training job.

- Service: ModelArts (ModelArts)
- API Version: v1
- Request: `GET /v2/{{project_id}}/training-jobs/{{training_job_id}}/ft-artifacts`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --training_job_id
    required    string    path    Training job ID For details about how to obtain the value, see [Querying the Training Job List](ListTrainingJobs.xml).
  --epoch
    optional    integer    query    Epoch.
  --limit
    optional    integer    query    Number of returned data entries.
  --loss
    optional    number    query    Loss value.
  --offset
    optional    integer    query    Offset of a data entry.
  --order_by_create_time_asc
    optional    boolean    query    Whether to sort by creation time.
  --status
    optional    string    query    Status.
  --steps
    optional    integer    query    Step count.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ModelArts ListFtArtifacts --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ModelArts ListFtArtifacts --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value",
    "training_job_id": "value"
  },
  "query": {
    "epoch": 1,
    "limit": 1,
    "loss": 1,
    "offset": 1,
    "order_by_create_time_asc": true,
    "status": "value",
    "steps": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ModelArts ListFtArtifacts --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  total
    integer    Number of data entries returned in this query.
  artifact_info.[N].artifact_type
    string    Artifact type. Options: final (final artifact) or middle (intermediate artifact).
  artifact_info.[N].is_best
    boolean    Whether it is the best.
  artifact_info.[N].artifact_id
    string    Artifact ID. For final artifacts, this is the model ID. For intermediate artifacts, this is the checkpoint ID.
  artifact_info.[N].continue_train_nums
    integer    Number of resumption tasks.
  artifact_info.[N].asset_id
    string    Asset ID after the artifact is published successfully.
  artifact_info.[N].asset_name
    string    Asset name after the artifact is published successfully.
  artifact_info.[N].status
    string    Publishing status.
  artifact_info.[N].epoch
    integer    Epoch.
  artifact_info.[N].steps
    integer    Step count.
  artifact_info.[N].loss
    number    Loss value
  artifact_info.[N].create_time
    string    Creation time.
  artifact_info.[N].publish_error_msg
    string    Error message when artifact publishing fails.
  artifact_info.[N].task_infos.[N].checkpoint_id
    string    Intermediate artifact ID.
  artifact_info.[N].task_infos.[N].continue_task_id
    string    Resumption task ID.
  artifact_info.[N].task_infos.[N].continue_task_name
    string    Resumption task name.
  artifact_info.[N].task_infos.[N].continue_train_type
    string    Resumption training type.
  artifact_info.[N].task_infos.[N].skipped_steps
    integer    Number of steps to skip. 0 indicates no skipping.
  artifact_info.[N].task_infos.[N].restore_training
    integer    Whether this is a resumption task.
    0: not a resumption task, 1: resumption task.
  artifact_info.[N].task_infos.[N].create_time
    string    Creation time.
  artifact_info.[N].task_infos.[N].checkpoint_config
    string    Intermediate artifact configuration.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifact_info": [
    {
      "artifact_id": "string",
      "artifact_type": "string",
      "asset_id": "string",
      "asset_name": "string",
      "continue_train_nums": 1,
      "create_time": "string",
      "epoch": 0,
      "is_best": true,
      "loss": 0,
      "publish_error_msg": "string",
      "status": "string",
      "steps": 0,
      "task_infos": [
        {
          "checkpoint_config": "string",
          "checkpoint_id": "string",
          "continue_task_id": "string",
          "continue_task_name": "string",
          "continue_train_type": "string",
          "create_time": "string",
          "restore_training": 0,
          "skipped_steps": 0
        }
      ]
    }
  ],
  "total": 1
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
