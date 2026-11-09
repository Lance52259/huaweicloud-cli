# UpdatePipelineInfo

Update pipeline info

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `PUT /v5/{{project_id}}/api/pipelines/{{pipeline_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --component_id
    optional    string    query    Micro service ID
  --definition
    required    string    body    **Definition**:
    Pipeline structure definition JSON. The structure of this field is complex. You are advised to edit the pipeline on the web UI and obtain the field from the API for [querying pipeline details](ShowPipelineDetail.xml).
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --is_publish
    required    boolean    body    **Definition:**
    Whether the pipeline is a change-triggered pipeline.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The pipeline is a change-triggered pipeline.
    - **false**: The pipeline is not a change-triggered pipeline.
    **Default value**:
    N/A
  --name
    required    string    body    **Parameter description**:
    Pipeline name.
    **Constraints**:
    None.
    **Value range**:
    The value can contain only letters, digits, hyphens (-), and underscores (_). The length is 1128 characters.
    **Default value**:
    None.
  --agency_name
    optional    string    body    **Parameter description**:
    Agency name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --cancel_strategy
    optional    object    body    **Parameter description**:
    Pipeline cancel run strategy.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --concurrency_control.concurrency_number
    optional    integer    body    **Definition**:
    [Number of concurrent pipeline executions](tag:hws,hws_hk,hws_eu,ctc,cmcc,g42,sbc,hcs,hcs_site,hcs_sm,hcs_sitesm,fcs)[. It varies by your package and purchased concurrency.](tag:hws,hws_hk,hws_eu,ctc,cmcc,g42,sbc)[.] (tag:hws,hws_hk,hws_eu,ctc,cmcc,g42,sbc,hcs,hcs_site,hcs_sm,hcs_sitesm,fcs)
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --concurrency_control.create_time
    optional    integer    body    **Parameter description**:
    Creation time.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --concurrency_control.enable
    optional    boolean    body    **Definition:**
    Whether to enable the rule.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: enabled.
    - **false**: disabled.
    **Default value**:
    N/A
  --concurrency_control.exceed_action
    optional    string    body    **Definition:**
    Policy when the number of concurrent requests exceeds the upper limit.
    **Constraints**:
    N/A
    **Value range**:
    - **ABORT**: Ignore the request.
    - **QUEUE**: Wait in a queue.
    **Default value**:
    N/A
  --concurrency_control.pipeline_id
    optional    string    body    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    32 characters.
    **Default value**:
    N/A
  --concurrency_control.update_time
    optional    integer    body    **Parameter description**:
    Update time.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --confidentiality_code
    optional    string    body    **Parameter description**:
    Pipeline confidentiality code.
    **Constraints**:
    This parameter is required in confidential scenarios; not applicable in non-confidential scenarios.
    **Value range**:
    N/A
    **Default value**:
    N/A
  --description
    optional    string    body    **Parameter description**:
    Pipeline description.
    **Constraints**:
    N/A
    **Value range**:
    Max. 1024 characters.
    **Default value**:
    N/A
  --disable_release_branch_management
    optional    boolean    body    **Parameter description**:
    Whether to disable auto-generated stages. This parameter applies only to change-based pipelines. The default value is false, indicating that auto-generated stages are enabled by default.
    **Constraints**:
    None.
    **Value range**:
    - **true**: Disable auto-generated stages.
    - **false**: Enable auto-generated stages.
    **Default value**:
    false.
  --execution_plans.[N]
    optional    array<object>    body    **Parameter description**:
    List of pipeline execution plans.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --group_id
    optional    string    body    **Parameter description**:
    Pipeline group ID.
    **Constraints**:
    None.
    **Value range**:
    32 characters, including only digits and letters.
    **Default value**:
    None.
  --id
    optional    string    body    **Parameter description**:
    Original pipeline ID, which is used for the cloning scenario.
    **Constraints**:
    None.
    **Value range**:
    32 characters, including only digits and letters.
    **Default value**:
    None.
  --manifest_version
    optional    string    body    **Definition:**
    Version of the pipeline structure definition.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    **3.0**.
  --project_id
    optional    string    body    **Parameter description**:
    Project ID.
    **Constraints**:
    None.
    **Value range**:
    32 characters, including only digits and letters.
    **Default value**:
    None.
  --project_name
    optional    string    body    **Parameter description**:
    Project name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --schedules.[N].days_of_week.[N]
    optional    array<integer>    body    **Parameter description**:
    Specific execution day in a week. Sunday to Saturday: **1** to **7**.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default value**:
    N/A.
  --schedules.[N].enable
    optional    boolean    body    **Parameter description**:
    Whether to enable.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --schedules.[N].name
    optional    string    body    **Parameter description**:
    Job name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --schedules.[N].time_zone
    optional    string    body    **Definition:**
    Time zone.
    **Constraints**:
    N/A
    **Value range**:
    - "China Standard Time".
    - "GMT Standard Time".
    - "South Africa Standard Time".
    - "Russian Standard Time".
    - "SE Asia Standard Time".
    - "Singapore Standard Time".
    - "Pacific SA Standard Time".
    - "E. South America Standard Time".
    - "Central Standard Time (Mexico)".
    - "Egypt Standard Time".
    - "Saudi Arabia Standard Time".
    **Default value**:
    N/A
  --schedules.[N].type
    optional    string    body    **Parameter description**:
    Job type.
    **Constraints**:
    None.
    **Value range**:
    Only **fixed** is supported.
    **Default value**:
    None.
  --schedules.[N].uuid
    optional    string    body    **Parameter description**:
    ID of a scheduled task.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --security_level
    optional    integer    body    **Definition**:
    Pipeline confidentiality level.
    **Constraints**:
    This parameter is required in confidential scenarios; not applicable in non-confidential scenarios.
    **Value range**:
    The value is a positive integer (**1** indicates the lowest security level).
    **Default value**:
    N/A
  --sources.[N].params.alias
    optional    string    body    **Definition:**
    Code repository alias.
    **Constraints**:
    N/A
    **Value range**:
    Enter a maximum of 128 characters. Only letters, digits, and underscores (_) are supported.
    **Default value**:
    N/A
  --sources.[N].params.codehub_id
    optional    string    body    **Parameter description**:
    CodeArts Repo code repository ID.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.default_branch
    optional    string    body    **Parameter description**:
    Default branch.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.endpoint_id
    optional    string    body    **Parameter description**:
    Code source endpoint ID.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.git_type
    optional    string    body    **Definition:**
    Code repository type.
    **Constraints**:
    N/A
    **Value range**:
    - **CodeArts Repo**.
    - **Gitee**.
    - **GitHub**.
    - **GitCode**.
    - **GitLab**.
    **Default value**:
    N/A
  --sources.[N].params.git_url
    optional    string    body    **Parameter description**:
    HTTPS address of the Git repository, for example, https://example.com/CloudPipelinezycs00001/2000.git.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.repo_name
    optional    string    body    **Parameter description**:
    Pipeline source name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.ssh_git_url
    optional    string    body    **Parameter description**:
    ssh_git address, for example, https://example.com/CloudPipelinezycs00001/2000.git.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.web_url
    optional    string    body    **Parameter description**:
    Web page URL.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].type
    optional    string    body    **Definition:**
    Pipeline source type. Currently, **code** and **artifact** are supported.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --triggers.[N].callback_url
    optional    string    body    **Parameter description**:
    Callback URL, which is generated when a webhook is registered.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --triggers.[N].endpoint_id
    optional    string    body    **Definition**:
    Code source endpoint ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --triggers.[N].events.[N].enable
    optional    boolean    body    **Definition:**
    Whether the code repository is available.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The code repository is available.
    - **false**: The code repository is unavailable.
    **Default value**:
    N/A
  --triggers.[N].events.[N].type
    optional    string    body    **Definition:**
    Event type.
    **Constraints**:
    N/A
    **Value range**:
    - **merge_request**: triggered by an MR.
    - **push**: triggered by code push.
    - **tag_push**: triggered by a tag.
    - **issue**: triggered by a Gitee repository issue.
    - **note**: triggered by a Gitee repository comment.
    **Default value**:
    N/A
  --triggers.[N].git_type
    optional    string    body    **Definition:**
    Type of the Git repository.
    **Constraints**:
    N/A
    **Value range**:
    - **CodeArts Repo**.
    - **Gitee**.
    - **GitHub**.
    - **GitCode**.
    - **GitLab**.
    **Default value**:
    N/A
  --triggers.[N].git_url
    optional    string    body    **Definition:**
    Git URL.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --triggers.[N].hook_id
    optional    string    body    **Parameter description**:
    Callback ID generated by the system.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --triggers.[N].is_auto_commit
    optional    boolean    body    **Definition:**
    Whether to automatically commit code. This feature is only available for Gitee repositories. After a webhook triggers a pipeline, a comment is automatically added.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The code is automatically committed.
    - **false**: The code is not automatically committed.
    **Default value**:
    N/A
  --triggers.[N].pipeline_id
    optional    string    body    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --triggers.[N].repo_id
    optional    string    body    **Parameter description**:
    Repo repository ID.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --triggers.[N].security_token
    optional    string    body    **Parameter description**:
    User token, which is generated when a webhook is registered.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --variable_group_ids.[N]
    optional    array<string>    body    **Parameter description**:
    List of associated common variable group IDs.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --variables.[N].description
    optional    string    body    **Parameter description**:
    Parameter description.
    **Constraints**:
    None.
    **Value range**:
    Up to 1024 characters.
    **Default value**:
    None.
  --variables.[N].is_reset
    optional    boolean    body    **Definition:**
    Whether to reset. If the auto-increment parameter is edited, the edited value is used. Otherwise, the last digit increases.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: Use the edited parameter value.
    - **false**: Use the auto-increment parameter.
    **Default value**:
    **false**.
  --variables.[N].is_runtime
    optional    boolean    body    **Definition:**
    Whether a parameter can be set at runtime.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter can be set at runtime.
    - **false**: The parameter cannot be set at runtime.
    **Default value**:
    **false**.
  --variables.[N].is_secret
    optional    boolean    body    **Definition:**
    Private parameter or not.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter is private.
    - **false**: The parameter is not private.
    **Default value**:
    **false**.
  --variables.[N].latest_value
    optional    string    body    **Definition:**
    Value of the parameter in the last run.
    **Constraints**:
    N/A
    **Value range**:
    Max. 8,192 characters.
    **Default value**:
    N/A
  --variables.[N].limits.[N]
    optional    array<object>    body    **Parameter description**:
    List of enumerated values.
    **Constraints**:
    None.
    **Value range**:
    Up to 1,024 characters.
    **Default value**:
    None.
  --variables.[N].name
    optional    string    body    **Definition:**
    Custom parameter name.
    **Constraints**:
    N/A
    **Value range**:
    Enter a maximum of 128 characters. Only letters, digits, and underscores (_) are supported.
    **Default value**:
    N/A
  --variables.[N].pipeline_id
    optional    string    body    **Definition**:
    Pipeline ID. Obtain the ID by calling the API for [querying pipelines](ListPipelines.xml). **pipelines.pipelineId** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    The value consists of 32 characters, including digits and letters.
    **Default value**:
    N/A
  --variables.[N].runtime_value
    optional    string    body    **Definition:**
    Input value of a parameter when the pipeline is executed.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --variables.[N].sequence
    optional    integer    body    **Parameter description**:
    Parameter sequence number, which starts from **1**.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --variables.[N].type
    optional    string    body    **Definition:**
    Custom parameter type.
    **Constraints**:
    N/A
    **Value range**:
    - **autoIncrement**: auto-increment parameter.
    - **enum**: enumerated parameter.
    - **string**: string parameter.
    **Default value**:
    N/A
  --variables.[N].value
    optional    string    body    **Parameter description**:
    Default value of a custom parameter.
    **Constraints**:
    None.
    **Value range**:
    Up to 8192 characters.
    **Default value**:
    None.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline UpdatePipelineInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline UpdatePipelineInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "agency_name": "value",
    "cancel_strategy": "value",
    "concurrency_control": {
      "concurrency_number": 4,
      "create_time": 1673495851000,
      "enable": false,
      "exceed_action": "ABORT",
      "pipeline_id": "847a5317086c41798469d0868535943a",
      "update_time": 1673495851000
    },
    "confidentiality_code": "value",
    "definition": "value",
    "description": "value",
    "disable_release_branch_management": true,
    "execution_plans": [
      {}
    ],
    "group_id": "value",
    "id": "value",
    "is_publish": true,
    "manifest_version": "value",
    "name": "value",
    "project_id": "value",
    "project_name": "value",
    "schedules": [
      {
        "days_of_week": [
          {}
        ],
        "enable": true,
        "name": "value",
        "time_zone": "value",
        "type": "value",
        "uuid": "value"
      }
    ],
    "security_level": 1,
    "sources": [
      {
        "params": {
          "alias": "",
          "codehub_id": 2111694089,
          "default_branch": "master",
          "endpoint_id": "",
          "git_type": "codehub",
          "git_url": "https://example.com/UnionSdkcsxm-wd00001/demo.git",
          "repo_name": "demo",
          "ssh_git_url": "git@example.com:UnionSdkcsxm-wd00001/demo.git",
          "web_url": ""
        },
        "type": "code"
      }
    ],
    "triggers": [
      {
        "callback_url": "value",
        "endpoint_id": "value",
        "events": [
          {
            "enable": true,
            "type": "value"
          }
        ],
        "git_type": "value",
        "git_url": "value",
        "hook_id": "value",
        "is_auto_commit": true,
        "pipeline_id": "value",
        "repo_id": "value",
        "security_token": "value"
      }
    ],
    "variable_group_ids": [
      {}
    ],
    "variables": [
      {
        "description": "value",
        "is_reset": true,
        "is_runtime": true,
        "is_secret": true,
        "latest_value": "value",
        "limits": [
          {}
        ],
        "name": "value",
        "pipeline_id": "value",
        "runtime_value": "value",
        "sequence": 1,
        "type": "value",
        "value": "value"
      }
    ]
  },
  "path": {
    "pipeline_id": "value",
    "project_id": "value"
  },
  "query": {
    "component_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline UpdatePipelineInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipeline_id": "8bfbd69eac154a0da341705a36294aca"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
