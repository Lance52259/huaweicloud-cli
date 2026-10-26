# BatchShowPipelinesLatestStatus

This interface is used to obtain pipeline status in batches. Only pipeline data with execution records is returned.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipelines/status`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --[N]
    required    array<string>    body    -
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline BatchShowPipelinesLatestStatus --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline BatchShowPipelinesLatestStatus --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline BatchShowPipelinesLatestStatus --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  artifact_params
    object    **Parameter description**:
    Artifact parameters.
    **Value range**:
    None.
  artifact_params.branch_filter
    string    **Parameter description**:
    Branch filter.
    **Value range**:
    None.
  artifact_params.organization
    string    **Parameter description**:
    Docker organization.
    **Value range**:
    None.
  artifact_params.package_name
    string    **Parameter description**:
    Package name.
    **Value range**:
    None.
  artifact_params.version
    string    **Parameter description**:
    Package version.
    **Value range**:
    None.
  build_params
    object    **Parameter description**:
    Build parameters.
    **Value range**:
    None.
  build_params.action
    string    **Definition:**
    Merge request type.
    **Value range**:
    - **open**: The merge request is opened.
    - **reopen**: The merge request is reopened.
    - **update**: The merge request is updated.
    - **merge**: The merge request is merged.
  build_params.build_type
    string    **Definition:**
    Triggered by a branch or a tag.
    **Value range**:
    - **branch**: triggered by a branch.
    - **tag**: triggered by a tag.
  build_params.codehub_id
    string    **Parameter description**:
    Repo code repository ID.
    **Value range**:
    None.
  build_params.commit_id
    string    **Definition:**
    Code repository commit ID.
    **Value range**:
    The value contains 40 characters.
  build_params.event_type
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
  build_params.git_url
    string    **Parameter description**:
    HTTPS address of the code repository.
    **Value range**:
    None.
  build_params.merge_id
    string    **Parameter description**:
    Merge request ID.
    **Value range**:
    None.
  build_params.message
    string    **Parameter description**:
    Code commit message.
    **Value range**:
    None.
  build_params.source_branch
    string    **Parameter description**:
    Source branch.
    **Value range**:
    None.
  build_params.source_codehub_http_url
    string    **Parameter description**:
    HTTP address of the source Repo code repository.
    **Value range**:
    None.
  build_params.source_codehub_id
    string    **Parameter description**:
    ID of the source Repo code repository.
    **Value range**:
    None.
  build_params.source_codehub_url
    string    **Parameter description**:
    Address of the source Repo code repository.
    **Value range**:
    None.
  build_params.tag
    string    **Parameter description**:
    Tag.
    **Value range**:
    None.
  build_params.target_branch
    string    **Parameter description**:
    Target branch.
    **Value range**:
    None.
  detail_url
    string    **Parameter description**:
    Address of the details page.
    **Value range**:
    None.
  end_time
    integer    **Definition:**
    Pipeline end time.
    **Value range**:
    N/A
  executor_id
    string    **Parameter description**:
    Executor ID.
    **Value range**:
    32 characters, including only digits and letters.
  executor_name
    string    **Parameter description**:
    Executor name.
    **Value range**:
    None.
  modify_url
    string    **Parameter description**:
    Address of the editing page.
    **Value range**:
    None.
  pipeline_id
    string    **Parameter description**:
    Pipeline ID.
    **Value range**:
    32 characters, including only digits and letters.
  pipeline_run_id
    string    **Parameter description**:
    Pipeline run ID.
    **Value range**:
    32 characters, including only digits and letters.
  run_number
    integer    **Parameter description**:
    Pipeline running sequence number.
    **Value range**:
    No less than **1**.
  stage_status_list
    array    **Parameter description**:
    Stage status information, including the detailed status information of each stage.
    **Constraints**:
    N/A
  stage_status_list.end_time
    string    **Parameter description**:
    Stage end time.
    **Value range**:
    None.
  stage_status_list.name
    string    **Parameter description**:
    Stage name.
    **Value range**:
    Enter only letters, digits, hyphens (-), underscores (_), commas (,), semicolons (;), colons (:), periods (.), slashes (/), parentheses (), and spaces. The value cannot start or end with a space, and the length is 1128 characters.
  stage_status_list.sequence
    integer    **Parameter description**:
    Stage sequence number. The value **0** indicates the first pipeline stage.
    **Value range**:
    No less than **0**.
  stage_status_list.start_time
    string    **Parameter description**:
    Stage start time.
    **Value range**:
    None.
  stage_status_list.status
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
    - **ASYNC_FAILED**: The stage failed during asynchronous execution.
    - **UNSELECTED**: The stage is unselected.
    - **REDISPATCH**: The stage is rescheduled.
  start_time
    integer    **Definition:**
    Pipeline start time.
    **Value range**:
    N/A
  status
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
  trigger_type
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
```

## Output Examples

### Successful response example (HTTP 200)

```json
[
  {
    "artifact_params": null,
    "build_params": {
      "action": null,
      "build_type": "branch",
      "codehub_id": 2111679719,
      "commit_id": "0cfeedae26b21e79cee71fea6497db329f06ea8e",
      "event_type": "Manual",
      "git_url": "https://example.com/CloudPipelinezycs00001/2000.git",
      "merge_id": null,
      "message": "Updating **file.md**.",
      "source_branch": null,
      "source_codehub_http_url": "string",
      "source_codehub_id": "string",
      "source_codehub_url": "string",
      "tag": null,
      "target_branch": "master"
    },
    "detail_url": "string",
    "end_time": 1674958429000,
    "executor_id": "847a5317086c41798469d0868535943a",
    "executor_name": "Beta environment account",
    "modify_url": "string",
    "pipeline_id": "bfbc13d216c344ab9905716a0c88f9c6",
    "pipeline_run_id": "dd6dca8c68974640b9ce4fe6dbc8089f",
    "run_number": 42,
    "stage_status_list": [
      {
        "end_time": null,
        "name": "Build and Check",
        "sequence": 0,
        "start_time": null,
        "status": "UNSELECTED"
      }
    ],
    "start_time": 1674958376000,
    "status": "FAILED",
    "trigger_type": "Manual"
  }
]
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
