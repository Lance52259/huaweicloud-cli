# ListPipelineRuns

Obtaining Pipeline Execution Records

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --end_time
    optional    string    body    **Definition:**
    Pipeline end time.
    **Constraints**:
    N/A
    **Value range**:
    The value can be a timestamp or in the YYYY-MM-DD HH:MM:SS format.
    **Default value**:
    N/A
  --executor_ids.[N]
    optional    array<string>    body    **Definition:**
    Executor ID list.
    **Constraints**:
    N/A
    **Value range**:
    32 characters, consisting of digits and letters.
    **Default value**:
    N/A
  --job_id
    optional    string    body    **Definition:**
    Job ID. This parameter takes effect only when show_job_details is true, and is used to filter execution records that contain the specified job.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --limit
    optional    integer    body    **Parameter description**:
    Number of records to be queried.
    **Constraints**:
    N/A
    **Value range**:
    No less than 0.
    **Default value**:
    N/A
  --offset
    optional    integer    body    **Parameter description**:
    Initial offset.
    **Constraints**:
    None.
    **Value range**:
    No less than **0**.
    **Default value**:
    None.
  --show_job_details
    optional    boolean    body    **Definition:**
    Whether to return job status details.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Return the job status list.
    - **false**: Do not return.
    **Default value**:
    false
  --sort_dir
    optional    string    body    **Definition:**
    Sorting rule.
    **Constraints**:
    N/A
    **Value range**:
    - **asc**: by sorting field in ascending order.
    - **desc**: by sorting field in descending order.
    **Default value**:
    N/A
  --sort_key
    optional    string    body    **Definition:**
    Sorting field.
    **Constraints**:
    N/A
    **Value range**:
    **start_time** - pipeline start time.
    **update_time** - pipeline update time.
    **Default value**:
    N/A
  --stage_id
    optional    string    body    **Definition:**
    Stage ID, used to specify the stage for which job status details are returned.
    **Constraints**:
    N/A
    **Value range**:
    32 characters, consisting of digits and letters.
    **Default value**:
    N/A. If left empty, the last stage of the pipeline is used by default.
  --start_time
    optional    string    body    **Definition:**
    Pipeline start time.
    **Constraints**:
    N/A
    **Value range**:
    The value can be a timestamp or in the YYYY-MM-DD HH:MM:SS format.
    **Default value**:
    N/A
  --status.[N]
    optional    array<string>    body    **Definition:**
    Pipeline status list.
    **Constraints**:
    N/A
    **Value range**:
    - **COMPLETED**: The instance is completed.
    - **RUNNING**: The instance is running.
    - **FAILED**: The instance failed.
    - **CANCELED**: The instance is canceled.
    - **PAUSED**: The instance is paused.
    - **SUSPEND**: The instance is suspended.
    - **IGNORED**: The pipeline is ignored.
    **Default value**:
    N/A
  --trigger_type.[N]
    optional    array<string>    body    **Definition:**
    Trigger type list.
    **Constraints**:
    N/A
    **Value range**:
    - **Manual**: Manual trigger.
    - **Scheduler**: Scheduled trigger.
    - **RollBack**: Rollback trigger.
    - **CreateTag**: Tag event trigger.
    - **Note**: Comment trigger.
    - **Issue**: Issue trigger.
    - **MR**: MR trigger.
    - **CR**: CR trigger.
    - **Generic**: Webhook trigger.
    - **Push**: Push event trigger.
    - **SubPipeline**: Sub-pipeline trigger.
    **Default value**:
    N/A
  --update_time
    optional    string    body    **Definition:**
    Pipeline update time.
    **Constraints**:
    N/A
    **Value range**:
    The value can be a timestamp or in the YYYY-MM-DD HH:MM:SS format.
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPipelineRuns --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPipelineRuns --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "end_time": "value",
    "executor_ids": [
      {}
    ],
    "job_id": "value",
    "limit": 1,
    "offset": 1,
    "show_job_details": true,
    "sort_dir": "value",
    "sort_key": "value",
    "stage_id": "value",
    "start_time": "value",
    "status": [
      {}
    ],
    "trigger_type": [
      {}
    ],
    "update_time": "value"
  },
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPipelineRuns --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  limit
    integer    **Parameter description**:
    Number of queried records.
    **Value range**:
    None.
  offset
    integer    **Parameter description**:
    Initial offset.
    **Value range**:
    None.
  pipeline_runs
    array    **Parameter description**:
    Pipeline running information list.
    **Value range**:
    None.
  pipeline_runs.artifact_params
    object    **Parameter description**:
    Artifact parameters.
    **Value range**:
    None.
  pipeline_runs.artifact_params.branch_filter
    string    **Parameter description**:
    Branch filter.
    **Value range**:
    None.
  pipeline_runs.artifact_params.organization
    string    **Parameter description**:
    Docker organization.
    **Value range**:
    None.
  pipeline_runs.artifact_params.package_name
    string    **Parameter description**:
    Package name.
    **Value range**:
    None.
  pipeline_runs.artifact_params.version
    string    **Parameter description**:
    Package version.
    **Value range**:
    None.
  pipeline_runs.build_params
    object    **Parameter description**:
    Build parameters.
    **Value range**:
    None.
  pipeline_runs.build_params.action
    string    **Definition:**
    Merge request type.
    **Value range**:
    - **open**: The merge request is opened.
    - **reopen**: The merge request is reopened.
    - **update**: The merge request is updated.
    - **merge**: The merge request is merged.
  pipeline_runs.build_params.build_type
    string    **Definition:**
    Triggered by a branch or a tag.
    **Value range**:
    - **branch**: triggered by a branch.
    - **tag**: triggered by a tag.
  pipeline_runs.build_params.codehub_id
    string    **Parameter description**:
    Repo code repository ID.
    **Value range**:
    None.
  pipeline_runs.build_params.commit_id
    string    **Parameter description**:
    Code repository commit ID.
    **Value range**:
    None.
  pipeline_runs.build_params.event_type
    string    **Definition:**
    Type of a running event.
    **Value range**:
    - **Manual**: triggered manually.
    - **Scheduler**: triggered by a scheduled task.
    - **MR**: triggered by an MR.
    - **Push**: triggered by a push event.
    - **CreateTag**: triggered by a tag.
    - **Issue**: triggered by an issue.
    - **Note**: triggered by a comment.
  pipeline_runs.build_params.git_url
    string    **Parameter description**:
    HTTPS address of the code repository.
    **Value range**:
    None.
  pipeline_runs.build_params.merge_id
    string    **Parameter description**:
    Merge request ID.
    **Value range**:
    None.
  pipeline_runs.build_params.message
    string    **Parameter description**:
    Code commit message.
    **Value range**:
    None.
  pipeline_runs.build_params.source_branch
    string    **Parameter description**:
    Source branch.
    **Value range**:
    None.
  pipeline_runs.build_params.source_codehub_http_url
    string    **Parameter description**:
    HTTP address of the source Repo code repository.
    **Value range**:
    None.
  pipeline_runs.build_params.source_codehub_id
    string    **Parameter description**:
    ID of the source Repo code repository.
    **Value range**:
    None.
  pipeline_runs.build_params.source_codehub_url
    string    **Parameter description**:
    Address of the source Repo code repository.
    **Value range**:
    None.
  pipeline_runs.build_params.tag
    string    **Parameter description**:
    Tag.
    **Value range**:
    None.
  pipeline_runs.build_params.target_branch
    string    **Parameter description**:
    Target branch.
    **Value range**:
    None.
  pipeline_runs.detail_url
    string    **Parameter description**:
    URL of the details page. If the region information in **x-auth-token** is empty, the details page URL is also empty.
    **Value range**:
    N/A
  pipeline_runs.end_time
    integer    **Definition:**
    Pipeline end time.
    **Value range**:
    N/A
  pipeline_runs.executor_id
    string    **Parameter description**:
    Executor ID.
    **Value range**:
    32 characters, including only digits and letters.
  pipeline_runs.executor_name
    string    **Parameter description**:
    Executor name.
    **Value range**:
    None.
  pipeline_runs.modify_url
    string    **Parameter description**:
    URL of the editing page. If the region information in **x-auth-token** is empty, the URL of the editing page is also empty.
    **Value range**:
    N/A
  pipeline_runs.pipeline_id
    string    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
  pipeline_runs.pipeline_run_id
    string    **Definition**:
    Pipeline run ID. The return value of the API for [starting a pipeline](RunPipeline.xml) is the pipeline run ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
  pipeline_runs.run_number
    integer    **Parameter description**:
    Pipeline running sequence number.
    **Value range**:
    No less than **1**.
  pipeline_runs.stage_status_list
    array    **Parameter description**:
    Stage information list.
    **Value range**:
    None.
  pipeline_runs.stage_status_list.end_time
    string    **Parameter description**:
    Stage end time.
    **Value range**:
    None.
  pipeline_runs.stage_status_list.id
    string    **Parameter description**:
    Stage ID.
    **Value range**:
    None.
  pipeline_runs.stage_status_list.name
    string    **Parameter description**:
    Stage name.
    **Value range**:
    Enter only letters, digits, hyphens (-), underscores (_), commas (,), semicolons (;), colons (:), periods (.), slashes (/), parentheses (), and spaces. The name cannot start or end with a space, and the length is 1128 characters.
  pipeline_runs.stage_status_list.sequence
    integer    **Parameter description**:
    Stage sequence number. The value **0** indicates the first pipeline stage.
    **Value range**:
    No less than **0**.
  pipeline_runs.stage_status_list.start_time
    string    **Parameter description**:
    Stage start time.
    **Value range**:
    None.
  pipeline_runs.stage_status_list.status
    string    **Definition:**
    Pipeline stage status.
    **Value range**:
    - **INIT**: The stage is being initialized.
    - **QUEUED**: The stage is queuing.
    - **RUNNING**: The stage is running.
    - **CANCELED**: The stage is canceled.
    - **COMPLETED**: The stage is completed.
    - **FAILED**: The stage is failed.
    - **SKIPPED**: The stage is skipped.
    - **IGNORED**: The stage is ignored.
    - **PAUSED**: The stage is paused.
    - **SUSPEND**: The stage is suspended.
    - **ASYNC_RUNNING**: The stage is running asynchronously.
    - **ASYNC_FAILED**: The pipeline failed during asynchronous execution.
    - **UNSELECTED**: The stage is unselected.
    - **REDISPATCH**: The stage is rescheduled.
  pipeline_runs.start_time
    integer    **Definition:**
    Pipeline start time.
    **Value range**:
    N/A
  pipeline_runs.status
    string    **Definition:**
    Pipeline run status.
    **Value range**:
    - **COMPLETED**: The instance is completed.
    - **RUNNING**: The instance is running.
    - **FAILED**: The instance failed.
    - **CANCELED**: The instance is canceled.
    - **PAUSED**: The instance is paused.
    - **SUSPEND**: The instance is suspended.
    - **IGNORED**: The instance is ignored.
  pipeline_runs.trigger_type
    string    **Definition:**
    Trigger type.
    **Value range**:
    - **Manual**: triggered manually.
    - **Scheduler**: triggered by a scheduled task.
    - **MR**: triggered by an MR.
    - **Push**: triggered by a push event.
    - **CreateTag**: triggered by a tag.
    - **Issue**: triggered by an issue.
    - **Note**: triggered by a comment.
  total
    integer    **Parameter description**:
    Total number of execution records.
    **Value range**:
    None.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "limit": 10,
  "offset": 0,
  "pipeline_runs": [
    {
      "artifact_params": null,
      "build_params": {
        "action": null,
        "build_type": "branch",
        "codehub_id": 2111669099,
        "commit_id": "984404f1a7cff7c0d01925dc1eaec00aacf0dcd4",
        "event_type": "Manual",
        "git_url": "https://example.com/0915-demo-build-lint00001/build-codecheck-example.git",
        "merge_id": null,
        "message": "Updated **readme2.md**",
        "source_branch": null,
        "source_codehub_http_url": "string",
        "source_codehub_id": "string",
        "source_codehub_url": "string",
        "tag": null,
        "target_branch": "master"
      },
      "detail_url": "string",
      "end_time": 1674962423000,
      "executor_id": "847a5317086c41798469d0868535943a",
      "executor_name": "Beta environment account",
      "modify_url": "string",
      "pipeline_id": "6d7fcc4192b14d928dd86dcc0ab5a88f",
      "pipeline_run_id": "6fd46591ad9f46dda269af2868e27f41",
      "run_number": 11,
      "stage_status_list": [
        {
          "end_time": null,
          "id": "string",
          "name": "Stage_1",
          "sequence": 0,
          "start_time": null,
          "status": "FAILED"
        }
      ],
      "start_time": 1674962399000,
      "status": "FAILED",
      "trigger_type": "Manual"
    }
  ],
  "total": 11
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
