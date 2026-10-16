# ShowPipelineRunDetail

This interface is used to obtain the pipeline status or pipeline execution details. Only the pipeline data with execution records is returned.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/pipeline-runs/detail`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --pipeline_run_id
    optional    string    query    Pipeline running instance ID
  --pipeline_run_number
    optional    string    query    Pipeline running number
```

## Examples

```bash
hcloud CodeArtsPipeline ShowPipelineRunDetail --cli-profile=profileName --project_id=value --pipeline_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  artifacts
    array    **Parameter description**:
    Artifacts after running a pipeline.
    **Value range**:
    None.
  artifacts.downloadUrl
    string    **Parameter description**:
    Artifact download address.
    **Value range**:
    None.
  artifacts.name
    string    **Parameter description**:
    Artifact name.
    **Value range**:
    None.
  artifacts.packageType
    string    **Parameter description**:
    Artifact type.
    **Value range**:
    None.
  artifacts.version
    string    **Parameter description**:
    Artifact version number.
    **Value range**:
    None.
  component_id
    string    **Definition**:
    Microservice ID. Obtain the ID by calling the API for [querying microservices](ListMicroservice.xml). **data.id** indicates the microservice ID.
    **Value range**:
    N/A
  current_system_time
    integer    **Parameter description**:
    Current system time.
    **Value range**:
    None.
  description
    string    **Definition:**
    Pipeline running description.
    **Value range**:
    Max. 1,024 characters.
  detail_url
    string    **Parameter description**:
    Address of the details page.
    **Value range**:
    None.
  domain_id
    string    **Definition:**
    Tenant ID, that is, domain ID of a user account.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
  end_time
    integer    **Definition:**
    Pipeline end time.
    **Value range**:
    N/A
  executor_id
    string    **Definition:**
    Operator ID, which is the user ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
  executor_name
    string    **Parameter description**:
    Executor name.
    **Value range**:
    None.
  group_id
    string    **Definition:**
    Group ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  group_name
    string    **Parameter description**:
    Group name.
    **Value range**:
    None.
  id
    string    **Definition**:
    Pipeline run ID. The return value of the API for [starting a pipeline](RunPipeline.xml) is the pipeline run ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
  is_publish
    boolean    **Definition:**
    Whether the pipeline is a change-triggered pipeline.
    **Value range**:
    - **true**: The pipeline is a change-triggered pipeline.
    - **false**: The pipeline is not a change-triggered pipeline.
  language
    string    **Parameter description**:
    Language. Currently, only Chinese and English are supported.
    **Value range**:
    zh-cn, en-us.
  manifest_version
    string    **Parameter description**:
    Pipeline version.
    **Value range**:
    The default value is **3.0**.
  name
    string    **Parameter description**:
    Pipeline name.
    **Value range**:
    The value can contain only letters, digits, hyphens (-), and underscores (_). The length is 1128 characters.
  pause_time
    integer    **Parameter description**:
    Pipeline pause time, the unit is millisecond.
    **Value range**:
    No less than **0**.
  pipeline_id
    string    **Parameter description**:
    Pipeline ID.
    **Value range**:
    32 characters, including only digits and letters.
  project_id
    string    **Parameter description**:
    Project ID.
    **Value range**:
    32 characters, including only digits and letters.
  region
    string    **Parameter description**:
    Region.
    **Value range**:
    None.
  run_number
    integer    **Parameter description**:
    Pipeline running sequence number.
    **Value range**:
    No less than **1**.
  sources
    array    **Parameter description**:
    Pipeline source information.
    **Value range**:
    None.
  sources.params
    object    **Parameter description**:
    Code source parameters.
    **Value range**:
    N/A
  sources.params.alias
    string    **Parameter description**:
    Code repository alias.
    **Value range**:
    None.
  sources.params.build_params
    object    **Parameter description**:
    Build parameters.
    **Value range**:
    N/A
  sources.params.build_params.action
    string    **Definition:**
    Merge request type.
    **Value range**:
    - **open**: The merge request is opened.
    - **reopen**: The merge request is reopened.
    - **update**: The merge request is updated.
    - **merge**: The merge request is merged.
  sources.params.build_params.build_type
    string    **Definition:**
    Triggered by a branch or a tag.
    **Value range**:
    - **branch**: triggered by a branch.
    - **tag**: triggered by a tag.
  sources.params.build_params.codehub_id
    string    **Parameter description**:
    Repo code repository ID.
    **Value range**:
    None.
  sources.params.build_params.commit_id
    string    **Parameter description**:
    Code repository commit ID.
    **Value range**:
    None.
  sources.params.build_params.event_type
    string    **Definition:**
    CodeArts project ID.
    **Value range**:
    - **Manual**: triggered manually.
    - **Scheduler**: triggered by a scheduled task.
    - **MR**: triggered by an MR.
    - **Push**: triggered by a push event.
    - **CreateTag**: triggered by a tag.
    - **Issue**: triggered by an issue.
    - **Note**: triggered by a comment.
  sources.params.build_params.merge_id
    string    **Parameter description**:
    Merge request ID.
    **Value range**:
    None.
  sources.params.build_params.message
    string    **Parameter description**:
    Code commit message.
    **Value range**:
    None.
  sources.params.build_params.source_branch
    string    **Parameter description**:
    Source branch.
    **Value range**:
    None.
  sources.params.build_params.source_codehub_http_url
    string    **Parameter description**:
    HTTP address of the source Repo code repository.
    **Value range**:
    None.
  sources.params.build_params.source_codehub_id
    string    **Parameter description**:
    ID of the source Repo code repository.
    **Value range**:
    None.
  sources.params.build_params.source_codehub_url
    string    **Parameter description**:
    Address of the source Repo code repository.
    **Value range**:
    None.
  sources.params.build_params.tag
    string    **Parameter description**:
    Tag.
    **Value range**:
    None.
  sources.params.build_params.target_branch
    string    **Parameter description**:
    Target branch.
    **Value range**:
    None.
  sources.params.build_params.virtual_merge_branch
    string    **Parameter description**:
    virtual merge branch.
    **Value range**:
    None.
  sources.params.build_params.virtual_merge_commit_id
    string    **Parameter description**:
    virtual merge commit ID.
    **Value range**:
    None.
  sources.params.codehub_id
    string    **Parameter description**:
    Repo code repository ID.
    **Value range**:
    None.
  sources.params.default_branch
    string    **Parameter description**:
    Default branch.
    **Value range**:
    None.
  sources.params.endpoint_id
    string    **Parameter description**:
    Endpoint ID.
    **Value range**:
    None.
  sources.params.git_type
    string    **Definition:**
    Code repository type.
    **Value range**:
    - **CodeArts Repo**.
    - **Gitee**.
    - **GitHub**.
    - **GitCode**.
    - **GitLab**.
  sources.params.git_url
    string    **Parameter description**:
    HTTPS address of the code repository.
    **Value range**:
    None.
  sources.params.repo_name
    string    **Parameter description**:
    Code repository name.
    **Value range**:
    None.
  sources.params.ssh_git_url
    string    **Parameter description**:
    SSH address of the code repository.
    **Value range**:
    None.
  sources.params.web_url
    string    **Parameter description**:
    Address of the code repository page.
    **Value range**:
    None.
  sources.type
    string    **Parameter description**:
    Source type.
    **Value range**:
    Currently, the **code** type is supported.
  stages
    array    **Parameter description**:
    Stage running information, including the detailed running information of each stage.
    **Constraints**:
    N/A.
  stages.category
    string    **Parameter description**:
    Stage type.
    **Value range**:
    None.
  stages.condition
    string    **Parameter description**:
    Running conditions.
    **Value range**:
    None.
  stages.depends_on
    array    **Definition:**
    Identifier of the dependency stage.
    **Value range**:
    N/A
  stages.end_time
    integer    **Definition:**
    Stage end time.
    **Value range**:
    N/A
  stages.id
    string    **Definition:**
    Stage ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.identifier
    string    **Parameter description**:
    Unique identifier of a stage.
    **Value range**:
    None.
  stages.is_select
    boolean    **Definition:**
    Selected or not.
    **Value range**:
    - **true**: selected.
    - **false**: not selected.
  stages.jobs
    array    **Definition:**
    Jobs.
    **Value range**:
    N/A
  stages.jobs.async
    string    **Definition:**
    Asynchronous or not.
    **Value range**:
    - **true**: asynchronous.
    - **false**: non-asynchronous.
  stages.jobs.category
    string    **Parameter description**:
    Job type.
    **Value range**:
    None.
  stages.jobs.condition
    string    **Parameter description**:
    Running conditions.
    **Value range**:
    None.
  stages.jobs.depends_on
    array    **Parameter description**:
    Dependency.
    **Value range**:
    None.
  stages.jobs.end_time
    integer    **Definition:**
    Job end time.
    **Value range**:
    N/A
  stages.jobs.exec_id
    string    **Parameter description**:
    Job execution ID.
    **Value range**:
    None.
  stages.jobs.id
    string    **Parameter description**:
    Job ID.
    **Value range**:
    None.
  stages.jobs.identifier
    string    **Parameter description**:
    Unique identifier of a job.
    **Value range**:
    None.
  stages.jobs.is_select
    boolean    **Definition:**
    Selected or not.
    **Value range**:
    - **true**: selected.
    - **false**: not selected.
  stages.jobs.last_dispatch_id
    string    **Parameter description**:
    ID of the job delivered last time.
    **Value range**:
    None.
  stages.jobs.message
    string    **Parameter description**:
    Error message.
    **Value range**:
    None.
  stages.jobs.name
    string    **Parameter description**:
    Job name.
    **Value range**:
    None.
  stages.jobs.resource
    string    **Parameter description**:
    Execution resources.
    **Value range**:
    None.
  stages.jobs.sequence
    integer    **Parameter description**:
    Serial number.
    **Value range**:
    None.
  stages.jobs.start_time
    integer    **Definition:**
    Job start time.
    **Value range**:
    N/A
  stages.jobs.status
    string    **Definition:**
    Status.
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
    - **REDISPATCH**: The job is rescheduled.
  stages.jobs.steps
    array    **Parameter description**:
    Step.
    **Value range**:
    None.
  stages.jobs.steps.business_type
    string    **Definition:**
    Extension type.
    **Value range**:
    - **Normal**.
    - **Build**.
    - **Test**.
    - **Check**.
    - **Deploy**.
  stages.jobs.steps.daily_build_number
    string    **Definition:**
    Build number.
    **Value range**:
    N/A
  stages.jobs.steps.end_time
    integer    **Definition:**
    Step end time.
    **Value range**:
    N/A
  stages.jobs.steps.endpoint_ids
    array    **Parameter description**:
    Endpoint ID list.
    **Value range**:
    None.
  stages.jobs.steps.id
    string    **Definition:**
    Step ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.jobs.steps.identifier
    string    **Parameter description**:
    Unique identifier.
    **Value range**:
    None.
  stages.jobs.steps.inputs
    array    **Parameter description**:
    Enter a parameter.
    **Value range**:
    None.
  stages.jobs.steps.inputs.key
    string    **Parameter description**:
    Enter the parameter name.
    **Value range**:
    None.
  stages.jobs.steps.inputs.value
    object    **Parameter description**:
    Enter the parameter value.
    **Value range**:
    None.
  stages.jobs.steps.last_dispatch_id
    string    **Definition:**
    ID of the last delivered task.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.jobs.steps.message
    string    **Parameter description**:
    Error message.
    **Value range**:
    None.
  stages.jobs.steps.multi_step_editable
    integer    **Definition:**
    Editable parameter or not.
    **Value range**:
    - **true**: editable.
    - **false**: not editable.
  stages.jobs.steps.name
    string    **Parameter description**:
    Step name.
    **Value range**:
    None.
  stages.jobs.steps.official_task_version
    string    **Parameter description**:
    Official extension version.
    **Value range**:
    None.
  stages.jobs.steps.sequence
    integer    **Parameter description**:
    Serial number.
    **Value range**:
    None.
  stages.jobs.steps.start_time
    integer    **Definition:**
    Step start time.
    **Value range**:
    N/A
  stages.jobs.steps.status
    string    **Definition:**
    Status.
    **Value range**:
    - **RUNNING**: Running.
    - **CANCELED**: The stage is canceled.
    - **COMPLETED**: The stage is completed.
    - **FAILED**: Failed.
  stages.jobs.steps.task
    string    **Parameter description**:
    Step extension name.
    **Value range**:
    None.
  stages.jobs.timeout
    string    **Parameter description**:
    Job timeout settings.
    **Value range**:
    None.
  stages.name
    string    **Parameter description**:
    Stage name.
    **Value range**:
    Enter only letters, digits, hyphens (-), underscores (_), commas (,), semicolons (;), colons (:), periods (.), slashes (/), parentheses (), and spaces. The name cannot start or end with a space, and the length is 1128 characters.
  stages.parallel
    string    **Parameter description**:
    Whether to execute jobs in parallel.
    **Value range**:
    None.
  stages.pause_time
    integer    **Definition:**
    Stage pause time, the unit is millisecond.
    **Value range**:
    No less than **0**.
  stages.post
    array    **Parameter description**:
    Stage exit.
    **Value range**:
    None.
  stages.post.business_type
    string    **Definition:**
    Extension type.
    **Value range**:
    - **Normal**.
    - **Build**.
    - **Test**.
    - **Check**.
    - **Deploy**.
  stages.post.daily_build_number
    string    **Definition:**
    Build number.
    **Value range**:
    N/A
  stages.post.end_time
    integer    **Definition:**
    Step end time.
    **Value range**:
    N/A
  stages.post.endpoint_ids
    array    **Parameter description**:
    Endpoint ID list.
    **Value range**:
    None.
  stages.post.id
    string    **Definition:**
    Step ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.post.identifier
    string    **Parameter description**:
    Unique identifier.
    **Value range**:
    None.
  stages.post.inputs
    array    **Parameter description**:
    Enter a parameter.
    **Value range**:
    None.
  stages.post.inputs.key
    string    **Parameter description**:
    Enter the parameter name.
    **Value range**:
    None.
  stages.post.inputs.value
    object    **Parameter description**:
    Enter the parameter value.
    **Value range**:
    None.
  stages.post.last_dispatch_id
    string    **Definition:**
    ID of the last delivered task.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.post.message
    string    **Parameter description**:
    Error message.
    **Value range**:
    None.
  stages.post.multi_step_editable
    integer    **Definition:**
    Editable parameter or not.
    **Value range**:
    - **true**: editable.
    - **false**: not editable.
  stages.post.name
    string    **Parameter description**:
    Step name.
    **Value range**:
    None.
  stages.post.official_task_version
    string    **Parameter description**:
    Official extension version.
    **Value range**:
    None.
  stages.post.sequence
    integer    **Parameter description**:
    Serial number.
    **Value range**:
    None.
  stages.post.start_time
    integer    **Definition:**
    Step start time.
    **Value range**:
    N/A
  stages.post.status
    string    **Definition:**
    Status.
    **Value range**:
    - **RUNNING**: Running.
    - **CANCELED**: The stage is canceled.
    - **COMPLETED**: The stage is completed.
    - **FAILED**: Failed.
  stages.post.task
    string    **Parameter description**:
    Step extension name.
    **Value range**:
    None.
  stages.pre
    array    **Parameter description**:
    Stage entry.
    **Value range**:
    None.
  stages.pre.business_type
    string    **Definition:**
    Extension type.
    **Value range**:
    - **Normal**.
    - **Build**.
    - **Test**.
    - **Check**.
    - **Deploy**.
  stages.pre.daily_build_number
    string    **Definition:**
    Build number.
    **Value range**:
    N/A
  stages.pre.end_time
    integer    **Definition:**
    Step end time.
    **Value range**:
    N/A
  stages.pre.endpoint_ids
    array    **Parameter description**:
    Endpoint ID list.
    **Value range**:
    None.
  stages.pre.id
    string    **Definition:**
    Step ID.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.pre.identifier
    string    **Parameter description**:
    Unique identifier.
    **Value range**:
    None.
  stages.pre.inputs
    array    **Parameter description**:
    Enter a parameter.
    **Value range**:
    None.
  stages.pre.inputs.key
    string    **Parameter description**:
    Enter the parameter name.
    **Value range**:
    None.
  stages.pre.inputs.value
    object    **Parameter description**:
    Enter the parameter value.
    **Value range**:
    None.
  stages.pre.last_dispatch_id
    string    **Definition:**
    ID of the last delivered task.
    **Value range**:
    The value consists of 32 characters, including digits and letters.
  stages.pre.message
    string    **Parameter description**:
    Error message.
    **Value range**:
    None.
  stages.pre.multi_step_editable
    integer    **Definition:**
    Editable parameter or not.
    **Value range**:
    - **true**: editable.
    - **false**: not editable.
  stages.pre.name
    string    **Parameter description**:
    Step name.
    **Value range**:
    None.
  stages.pre.official_task_version
    string    **Parameter description**:
    Official extension version.
    **Value range**:
    None.
  stages.pre.sequence
    integer    **Parameter description**:
    Serial number.
    **Value range**:
    None.
  stages.pre.start_time
    integer    **Definition:**
    Step start time.
    **Value range**:
    N/A
  stages.pre.status
    string    **Definition:**
    Status.
    **Value range**:
    - **RUNNING**: Running.
    - **CANCELED**: The stage is canceled.
    - **COMPLETED**: The stage is completed.
    - **FAILED**: Failed.
  stages.pre.task
    string    **Parameter description**:
    Step extension name.
    **Value range**:
    None.
  stages.run_always
    boolean    **Definition:**
    Whether to always run.
    **Value range**:
    - **true**: always run.
    - **false**: not always run.
  stages.sequence
    integer    **Parameter description**:
    Serial number.
    **Value range**:
    No less than **0**.
  stages.start_time
    integer    **Definition:**
    Stage start time.
    **Value range**:
    N/A
  stages.status
    string    **Definition:**
    Status.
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
  subject_id
    string    **Definition**:
    Pipeline run ID. The return value of the API for [starting a pipeline](RunPipeline.xml) is the pipeline run ID.
    **Value range**:
    N/A
  trigger_type
    string    **Definition:**
    Pipeline trigger type.
    - **Manual**: triggered manually.
    - **Scheduler**: triggered by a scheduled task.
    - **MR**: triggered by an MR.
    - **Push**: triggered by a push event.
    - **CreateTag**: triggered by a tag.
    - **Issue**: triggered by an issue.
    - **Note**: triggered by a comment.
    **Value range**:
    N/A
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "artifacts": [
    {
      "downloadUrl": "string",
      "name": "string",
      "packageType": "string",
      "version": "string"
    }
  ],
  "component_id": "",
  "current_system_time": 0,
  "description": "",
  "detail_url": "string",
  "domain_id": "ce8df55870164338a72d7e828a966a2a",
  "end_time": 1674907589000,
  "executor_id": "847a5317086c41798469d0868535943a",
  "executor_name": "Beta environment account.",
  "group_id": "string",
  "group_name": "string",
  "id": "7ba7be7de80c4b819f4c9e3c8ea79c7b",
  "is_publish": false,
  "language": "zh-cn",
  "manifest_version": 3,
  "name": "Test parent pipeline.",
  "pause_time": 1000,
  "pipeline_id": "7bcedd0f556a4baead77105f8b238dde",
  "project_id": "6428c2e2b4b64affa14ec80896695c49",
  "region": "{region}",
  "run_number": 1,
  "sources": [
    {
      "params": {
        "alias": "",
        "build_params": {
          "action": null,
          "build_type": "branch",
          "codehub_id": 2111669099,
          "commit_id": "04a87f451e7b5ca46593c9997d3fa8b7720007cc",
          "event_type": "Manual",
          "merge_id": null,
          "message": "Updating **readme2.md**.",
          "source_branch": null,
          "source_codehub_http_url": "string",
          "source_codehub_id": "string",
          "source_codehub_url": "string",
          "tag": null,
          "target_branch": "master",
          "virtual_merge_branch": "string",
          "virtual_merge_commit_id": "string"
        },
        "codehub_id": 2111669099,
        "default_branch": "master",
        "endpoint_id": "da10df00fb364236bc59549020a9076e",
        "git_type": "codehub",
        "git_url": "https://example.com/0915-demo-build-lint00001/build-codecheck-example.git",
        "repo_name": "build-codecheck-example",
        "ssh_git_url": "git@example.com:0915-demo-build-lint00001/build-codecheck-example.git",
        "web_url": ""
      },
      "type": "code"
    }
  ],
  "stages": [
    {
      "category": null,
      "condition": null,
      "depends_on": [
        "string"
      ],
      "end_time": 1674998165000,
      "id": "ade35e3345ed46579aa7e637547c74ea",
      "identifier": 0,
      "is_select": true,
      "jobs": [
        {
          "async": null,
          "category": null,
          "condition": null,
          "depends_on": [
            "string"
          ],
          "end_time": 1674998165000,
          "exec_id": "string",
          "id": "9844c5c7cca449498b208d3adeb0e315",
          "identifier": "16748933105556458214f-3795-44d3-86bb-691d1b5d4a1f",
          "is_select": true,
          "last_dispatch_id": "b79ce1bacbe64a42a020270671d9b473",
          "message": null,
          "name": "clone-build-upload",
          "resource": null,
          "sequence": 0,
          "start_time": 1674998128000,
          "status": "COMPLETED",
          "steps": [
            {
              "business_type": "Normal",
              "daily_build_number": "20260318.6",
              "end_time": 1674907513000,
              "endpoint_ids": null,
              "id": "ed3063666ad0487aaec3aa6267186471",
              "identifier": null,
              "inputs": [
                {
                  "key": "approvers",
                  "value": "847a5317086c41798469d0868535943a"
                }
              ],
              "last_dispatch_id": "dc2068e5e230408fbb3eb9e04ae7dc8e",
              "message": null,
              "multi_step_editable": 0,
              "name": "Manual review.",
              "official_task_version": null,
              "sequence": 0,
              "start_time": 1674907506000,
              "status": "COMPLETED",
              "task": "official_devcloud_checkpoint"
            }
          ],
          "timeout": ""
        }
      ],
      "name": "Stage_1",
      "parallel": null,
      "pause_time": 1000,
      "post": [
        {
          "business_type": "Normal",
          "daily_build_number": "20260318.6",
          "end_time": 1674907513000,
          "endpoint_ids": null,
          "id": "ed3063666ad0487aaec3aa6267186471",
          "identifier": null,
          "inputs": [
            {
              "key": "approvers",
              "value": "847a5317086c41798469d0868535943a"
            }
          ],
          "last_dispatch_id": "dc2068e5e230408fbb3eb9e04ae7dc8e",
          "message": null,
          "multi_step_editable": 0,
          "name": "Manual review.",
          "official_task_version": null,
          "sequence": 0,
          "start_time": 1674907506000,
          "status": "COMPLETED",
          "task": "official_devcloud_checkpoint"
        }
      ],
      "pre": [
        {
          "business_type": "Normal",
          "daily_build_number": "20260318.6",
          "end_time": 1674907513000,
          "endpoint_ids": null,
          "id": "ed3063666ad0487aaec3aa6267186471",
          "identifier": null,
          "inputs": [
            {
              "key": "approvers",
              "value": "847a5317086c41798469d0868535943a"
            }
          ],
          "last_dispatch_id": "dc2068e5e230408fbb3eb9e04ae7dc8e",
          "message": null,
          "multi_step_editable": 0,
          "name": "Manual review.",
          "official_task_version": null,
          "sequence": 0,
          "start_time": 1674907506000,
          "status": "COMPLETED",
          "task": "official_devcloud_checkpoint"
        }
      ],
      "run_always": false,
      "sequence": 0,
      "start_time": 1674998127000,
      "status": "COMPLETED"
    }
  ],
  "start_time": 1674907575000,
  "status": "COMPLETED",
  "subject_id": "7ba7be7de80c4b819f4c9e3c8ea79c7b",
  "trigger_type": "Manual"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
