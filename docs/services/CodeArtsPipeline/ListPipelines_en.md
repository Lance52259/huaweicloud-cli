# ListPipelines

Obtaining the Pipeline List/Obtaining the Pipeline Execution Status of a Project

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipelines/list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --by_group
    optional    boolean    body    **Definition:**
    Whether to query by group.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The query is performed by group.
    - **false**: The query is not performed by group.
    **Default value**:
    N/A
  --component_id
    optional    string    body    **Definition**:
    Microservice ID. Obtain the ID by calling the API for [querying microservices](ListMicroservice.xml). **data.id** indicates the microservice ID.
    **Constraints**:
    N/A
    **Value range**:
    32 characters.
    **Default value**:
    N/A
  --creator_id
    optional    string    body    **Definition:**
    Creator ID, that is, the user ID.
    **Constraints**:
    N/A
    **Value range**:
    Each ID contains 32 characters.
    **Default value**:
    N/A
  --creator_ids.[N]
    optional    array<string>    body    **Parameter description**:
    Creator ID list.
    **Constraints**:
    None.
    **Value range**:
    Each ID contains 32 characters.
    **Default value**:
    None.
  --dev_uc_security_level_list.[N]
    optional    array<integer>    body    **Definition**:
    DevUC pipeline security level list.
    **Constraints**:
    This field is unavailable when information security control is not applied.
    **Value range**:
    **0** or a positive integer.
    **0**: No security level is set.
    **1**: lowest security level.
    **Default value**:
    N/A
  --end_time
    optional    string    body    **Definition:**
    Pipeline end time.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --exclude_pipeline_id
    optional    string    body    **Definition:**
    Excluded pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
  --executor_ids.[N]
    optional    array<string>    body    **Parameter description**:
    Executor ID list.
    **Constraints**:
    None.
    **Value range**:
    Each ID contains 32 characters.
    **Default value**:
    None.
  --group_path_id
    optional    string    body    **Parameter description**:
    Pipeline group ID.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --include_pipeline_id
    optional    string    body    **Definition:**
    Included pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
    **Default value**:
    N/A
  --is_banned
    optional    boolean    body    **Definition:**
    Whether to include disabled pipelines.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Disabled pipelines are included.
    - **false**: Disabled pipelines are not included.
    **Default value**:
    N/A
  --is_publish
    optional    boolean    body    **Definition:**
    Whether the pipeline is a change-triggered pipeline.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The pipeline is a change-triggered pipeline.
    - **false**: The pipeline is not a change-triggered pipeline.
    **Default value**:
    N/A
  --limit
    optional    integer    body    **Parameter description**:
    Number of records to be queried.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --manifest_version_list.[N]
    optional    array<string>    body    **Definition:**
    Pipeline version list.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --name
    optional    string    body    **Parameter description**:
    Pipeline name. Fuzzy search is supported.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --offset
    optional    integer    body    **Parameter description**:
    Initial offset.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --pipeline_run_update_time
    optional    string    body    **Definition:**
    Pipeline run update time.
    **Constraints**:
    N/A
    **Value range**:
    Timestamp or yyyy-MM-dd HH:mm:ss format.
    **Default value**:
    N/A
  --project_id
    optional    string    body    **Definition:**
    CodeArts project ID.
    **Constraints**:
    N/A
    **Value range**:
    Each ID consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --project_ids.[N]
    optional    array<string>    body    **Definition:**
    CodeArts project IDs.
    **Constraints**:
    N/A
    **Value range**:
    Each ID consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --query_new
    optional    boolean    body    **Definition:**
    Whether to query only pipelines of the new version.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Only pipelines of the new version are queried.
    - **false**: Pipelines of the new and the old version are queried.
    **Default value**:
    **true**.
  --security_level_list.[N]
    optional    array<integer>    body    **Definition**:
    Pipeline security level.
    **Constraints**:
    This field is unavailable when information security control is not applied.
    **Value range**:
    **0** or a positive integer.
    **0**: No security level is set.
    **1**: lowest security level.
    **Default value**:
    N/A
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
    - **name**: pipeline name.
    - **create_time**: creation time.
    - **update_time**: update time.
    **Default value**:
    N/A
  --start_time
    optional    string    body    **Definition:**
    Pipeline start time.
    **Constraints**:
    N/A
    **Value range**:
    N/A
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
  --tag_list.[N]
    optional    array<string>    body    **Definition:**
    Pipeline tag list.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListPipelines --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListPipelines --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "by_group": true,
    "component_id": "value",
    "creator_id": "value",
    "creator_ids": [
      {}
    ],
    "dev_uc_security_level_list": [
      {}
    ],
    "end_time": "value",
    "exclude_pipeline_id": "value",
    "executor_ids": [
      {}
    ],
    "group_path_id": "value",
    "include_pipeline_id": "value",
    "is_banned": true,
    "is_publish": true,
    "limit": 1,
    "manifest_version_list": [
      {}
    ],
    "name": "value",
    "offset": 1,
    "pipeline_run_update_time": "value",
    "project_id": "value",
    "project_ids": [
      {}
    ],
    "query_new": true,
    "security_level_list": [
      {}
    ],
    "sort_dir": "value",
    "sort_key": "value",
    "start_time": "value",
    "status": [
      {}
    ],
    "tag_list": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListPipelines --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  current_system_time
    integer    **Definition:**
    Current system time.
    **Value range**:
    N/A
  highest_confidentiality
    object    **Definition:**
    Highest confidentiality level.
    **Constraints**:
    This field is unavailable when information security control is not applied.
    **Value range**:
    N/A
  highest_confidentiality.code
    string    **Definition:**
    Logical ID of the confidentiality level.
    **Value range**:
    N/A
  highest_confidentiality.id
    string    **Definition:**
    Confidentiality level ID.
    **Value range**:
    N/A
  highest_confidentiality.reserve_1
    string    **Definition:**
    Reserved field.
    **Value range**:
    N/A
  highest_confidentiality.sequence
    integer    **Definition:**
    Confidentiality level sequence number. A larger value indicates a higher confidentiality level.
    **Value range**:
    Positive integer.
  highest_confidentiality.value
    string    **Definition:**
    Chinese name of the confidentiality level.
    **Value range**:
    N/A
  highest_confidentiality.value_en
    string    **Definition:**
    English name of the confidentiality level.
    **Value range**:
    N/A
  limit
    integer    **Parameter description**:
    Number of queried records.
    **Value range**:
    None.
  number_of_hidden_data
    integer    **Definition:**
    Number of hidden data records.
    **Constraints**:
    This field is unavailable when information security control is not applied.
    **Value range**:
    N/A
  offset
    integer    **Parameter description**:
    Initial offset.
    **Value range**:
    None.
  pipelines
    array    **Parameter description**:
    Pipeline.
    **Value range**:
    None.
  pipelines.banned
    boolean    **Definition:**
    Whether the pipeline is disabled.
    **Value range**:
    - **true**: The pipeline is disabled.
    - **false**: The pipeline is not disabled.
  pipelines.component_id
    string    **Parameter description**:
    Component ID.
    **Value range**:
    None.
  pipelines.convert_sign
    integer    **Parameter description**:
    Sign of converting an old version to a new version.
    **Value range**:
    None.
  pipelines.create_time
    integer    **Parameter description**:
    Creation time.
    **Value range**:
    None.
  pipelines.description
    string    **Definition:**
    Pipeline description.
    **Value range**:
    N/A
  pipelines.is_collect
    boolean    **Definition:**
    Whether to add the pipeline to favorites.
    **Value range**:
    - **true**: The pipeline has been added to favorites.
    - **false**: The pipeline is not added to favorites.
  pipelines.is_publish
    boolean    **Definition:**
    Whether the pipeline is a change-triggered pipeline.
    **Value range**:
    - **true**: The pipeline is a change-triggered pipeline.
    - **false**: The pipeline is not a change-triggered pipeline.
  pipelines.latest_run
    object    **Parameter description**:
    Latest running information.
    **Value range**:
    None.
  pipelines.latest_run.artifact_params
    object    **Parameter description**:
    Artifact parameters.
    **Value range**:
    None.
  pipelines.latest_run.artifact_params.branch_filter
    string    **Parameter description**:
    Branch filter.
    **Value range**:
    None.
  pipelines.latest_run.artifact_params.organization
    string    **Parameter description**:
    Docker organization.
    **Value range**:
    None.
  pipelines.latest_run.artifact_params.package_name
    string    **Parameter description**:
    Package name.
    **Value range**:
    None.
  pipelines.latest_run.artifact_params.version
    string    **Parameter description**:
    Package version.
    **Value range**:
    None.
  pipelines.latest_run.build_params
    object    **Parameter description**:
    Build parameters.
    **Value range**:
    None.
  pipelines.latest_run.build_params.action
    string    **Definition:**
    Merge request type.
    **Value range**:
    - **open**: The merge request is opened.
    - **reopen**: The merge request is reopened.
    - **update**: The merge request is updated.
    - **merge**: The merge request is merged.
  pipelines.latest_run.build_params.build_type
    string    **Definition:**
    Triggered by a branch or a tag.
    **Value range**:
    - **branch**: triggered by a branch.
    - **tag**: triggered by a tag.
  pipelines.latest_run.build_params.codehub_id
    string    **Parameter description**:
    Repo code repository ID.
    **Value range**:
    None.
  pipelines.latest_run.build_params.commit_id
    string    **Definition:**
    Code repository commit ID.
    **Value range**:
    The value contains 40 characters.
  pipelines.latest_run.build_params.event_type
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
  pipelines.latest_run.build_params.git_url
    string    **Parameter description**:
    HTTPS address of the code repository.
    **Value range**:
    None.
  pipelines.latest_run.build_params.merge_id
    string    **Parameter description**:
    Merge request ID.
    **Value range**:
    None.
  pipelines.latest_run.build_params.message
    string    **Parameter description**:
    Code commit message.
    **Value range**:
    None.
  pipelines.latest_run.build_params.source_branch
    string    **Parameter description**:
    Source branch.
    **Value range**:
    None.
  pipelines.latest_run.build_params.source_codehub_http_url
    string    **Parameter description**:
    HTTP address of the source Repo code repository.
    **Value range**:
    None.
  pipelines.latest_run.build_params.source_codehub_id
    string    **Parameter description**:
    ID of the source Repo code repository.
    **Value range**:
    None.
  pipelines.latest_run.build_params.source_codehub_url
    string    **Parameter description**:
    Address of the source Repo code repository.
    **Value range**:
    None.
  pipelines.latest_run.build_params.tag
    string    **Parameter description**:
    Tag.
    **Value range**:
    None.
  pipelines.latest_run.build_params.target_branch
    string    **Parameter description**:
    Target branch.
    **Value range**:
    None.
  pipelines.latest_run.detail_url
    string    **Parameter description**:
    Address of the details page.
    **Value range**:
    None.
  pipelines.latest_run.end_time
    integer    **Definition:**
    Pipeline end time.
    **Value range**:
    N/A
  pipelines.latest_run.executor_id
    string    **Parameter description**:
    Executor ID.
    **Value range**:
    None.
  pipelines.latest_run.executor_name
    string    **Parameter description**:
    Executor name.
    **Value range**:
    None.
  pipelines.latest_run.modify_url
    string    **Parameter description**:
    Address of the editing page.
    **Value range**:
    None.
  pipelines.latest_run.pipeline_id
    string    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Value range**:
    N/A
  pipelines.latest_run.pipeline_run_id
    string    **Definition**:
    Pipeline run ID. The return value of the API for [starting a pipeline](RunPipeline.xml) is the pipeline run ID.
    **Value range**:
    N/A
  pipelines.latest_run.run_number
    integer    **Parameter description**:
    Pipeline running sequence number.
    **Value range**:
    No less than **1**.
  pipelines.latest_run.stage_status_list
    array    **Definition:**
    Stage information list.
    **Value range**:
    N/A
  pipelines.latest_run.stage_status_list.end_time
    string    **Parameter description**:
    Stage end time.
    **Value range**:
    None.
  pipelines.latest_run.stage_status_list.id
    string    **Parameter description**:
    Stage ID.
    **Value range**:
    None.
  pipelines.latest_run.stage_status_list.name
    string    **Parameter description**:
    Stage name.
    **Value range**:
    Enter only letters, digits, hyphens (-), underscores (_), commas (,), semicolons (;), colons (:), periods (.), slashes (/), parentheses (), and spaces. The name cannot start or end with a space, and the length is 1128 characters.
  pipelines.latest_run.stage_status_list.sequence
    integer    **Parameter description**:
    Stage sequence number. The value **0** indicates the first pipeline stage.
    **Value range**:
    No less than **0**.
  pipelines.latest_run.stage_status_list.start_time
    string    **Parameter description**:
    Stage start time.
    **Value range**:
    None.
  pipelines.latest_run.stage_status_list.status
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
  pipelines.latest_run.start_time
    integer    **Definition:**
    Pipeline start time.
    **Value range**:
    N/A
  pipelines.latest_run.status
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
  pipelines.latest_run.trigger_type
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
  pipelines.manifest_version
    string    **Parameter description**:
    Pipeline version.
    **Value range**:
    The default value is **3.0**.
  pipelines.name
    string    **Parameter description**:
    Pipeline name.
    **Value range**:
    The value can contain only letters, digits, hyphens (-), and underscores (_). The length is 1128 characters.
  pipelines.pipeline_id
    string    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
  pipelines.project_id
    string    **Parameter description**:
    Project ID.
    **Value range**:
    32 characters, including only digits and letters.
  pipelines.project_name
    string    **Parameter description**:
    Project name.
    **Value range**:
    None.
  pipelines.security_level
    integer    **Definition**:
    Pipeline security level.
    **Value range**:
    The value is a positive integer.
    **null**: No security level is set.
    **1**: lowest security level.
  pipelines.tag_list
    array    **Definition:**
    Pipeline tag list.
    **Value range**:
    N/A
  pipelines.tag_list.color
    string    **Definition:**
    Tag color.
    **Value range**:
    N/A
  pipelines.tag_list.create_time
    integer    **Definition:**
    Creation time.
    **Value range**:
    N/A
  pipelines.tag_list.creator_id
    string    **Definition:**
    Creator ID.
    **Value range**:
    N/A
  pipelines.tag_list.domain_id
    string    **Definition:**
    Tenant ID.
    **Value range**:
    N/A
  pipelines.tag_list.name
    string    **Definition:**
    Tag name.
    **Value range**:
    N/A
  pipelines.tag_list.project_id
    string    **Definition:**
    Project ID.
    **Value range**:
    N/A
  pipelines.tag_list.tag_id
    string    **Definition:**
    Tag ID.
    **Value range**:
    N/A
  pipelines.tag_list.update_time
    integer    **Definition:**
    Update time.
    **Value range**:
    N/A
  pipelines.tag_list.updater_id
    string    **Definition:**
    Updater ID.
    **Value range**:
    N/A
  total
    integer    **Parameter description**:
    Total number of records.
    **Value range**:
    None.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "current_system_time": 0,
  "highest_confidentiality": {
    "code": "string",
    "id": "string",
    "reserve_1": "string",
    "sequence": 0,
    "value": "string",
    "value_en": "string"
  },
  "limit": 10,
  "number_of_hidden_data": 0,
  "offset": 0,
  "pipelines": [
    {
      "banned": true,
      "component_id": "",
      "convert_sign": 0,
      "create_time": 1674893313000,
      "description": "string",
      "is_collect": true,
      "is_publish": false,
      "latest_run": {
        "artifact_params": null,
        "build_params": {
          "action": null,
          "build_type": "branch",
          "codehub_id": 2111669099,
          "commit_id": "984404f1a7cff7c0d01925dc1eaec00aacf0dcd4",
          "event_type": "Manual",
          "git_url": "https://example.com/0915-demo-build-lint00001/build-codecheck-example.git",
          "merge_id": null,
          "message": "Updating **readme2.md**.",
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
            "end_time": "2023-01-29 11:20:23",
            "id": "string",
            "name": "Stage_1",
            "sequence": 0,
            "start_time": "2023-01-29 11:19:59",
            "status": "FAILED"
          }
        ],
        "start_time": 1674962399000,
        "status": "FAILED",
        "trigger_type": "Manual"
      },
      "manifest_version": 3,
      "name": "Do not move the git-mvn-upload-demo.",
      "pipeline_id": "6d7fcc4192b14d928dd86dcc0ab5a88f",
      "project_id": "958a367001a24870a1002349e2e35914",
      "project_name": "Test project.",
      "security_level": 0,
      "tag_list": [
        {
          "color": "string",
          "create_time": 0,
          "creator_id": "string",
          "domain_id": "string",
          "name": "string",
          "project_id": "string",
          "tag_id": "string",
          "update_time": 0,
          "updater_id": "string"
        }
      ]
    }
  ],
  "total": 14355
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
