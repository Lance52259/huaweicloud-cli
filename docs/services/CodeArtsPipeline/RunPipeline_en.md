# RunPipeline

Execute Pipeline

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v5/{{project_id}}/api/pipelines/{{pipeline_id}}/run`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --pipeline_id
    required    string    path    Pipeline ID
  --choose_jobs.[N]
    optional    array<string>    body    **Parameter description**:
    Pipeline jobs selected to run.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --choose_stages.[N]
    optional    array<string>    body    **Parameter description**:
    Selected pipeline stages. The priority is higher than that of **choose_jobs**. That is, if a stage is not selected, jobs (selected in **choose_jobs**) under this stage are ignored.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default value**:
    N/A.
  --description
    optional    string    body    **Definition:**
    Pipeline running description.
    **Constraints**:
    N/A
    **Value range**:
    Max. 1,024 characters.
    **Default value**:
    N/A
  --execution_plan_id
    optional    string    body    **Parameter description**:
    Execution plan used to run the pipeline.
    **Constraints**:
    N/A.
    **Value range**:
    N/A.
    **Default value**:
    N/A.
  --sources.[N].params.alias
    optional    string    body    **Parameter description**:
    Code repository alias. The alias is user-defined and is used to distinguish system parameters when there are multiple repositories. For example, A_REPO_COMMIT_ID, B_REPO_COMMIT_ID.
    **Constraints**:
    N/A.
    **Value Range**:
    N/A.
    **Default value**:
    N/A.
  --sources.[N].params.build_params.build_type
    optional    string    body    **Definition:**
    Code repository trigger type. The options include **branch** (triggered by a branch) and **tag** (triggered by a tag).
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sources.[N].params.build_params.event_type
    optional    string    body    **Definition:**
    Pipeline trigger mode.
    - **Manual**: triggered manually.
    - **Scheduler**: triggered by a scheduled task.
    - **MR**: triggered by an MR.
    - **Push**: triggered by a push event.
    - **CreateTag**: triggered by a tag.
    - **Issue**: triggered by an issue.
    - **Note**: triggered by a comment.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sources.[N].params.build_params.tag
    optional    string    body    **Parameter description**:
    Tag for triggering a pipeline.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sources.[N].params.build_params.target_branch
    optional    string    body    **Parameter description**:
    Branch that triggers the pipeline execution.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.change_request_ids.[N]
    optional    array<string>    body    **Definition**:
    Change IDs of the change-triggered pipeline. Obtain the ID by calling the API for [querying changes](ListChangeRequests.xml). **data.id** indicates the pipeline ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sources.[N].params.codehub_id
    optional    string    body    **Definition:**
    ID of a CodeArts Repo repository. You can obtain the ID by calling the API for querying a code repository.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sources.[N].params.default_branch
    optional    string    body    **Parameter description**:
    Default branch of the code repository for pipeline execution.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --sources.[N].params.endpoint_id
    optional    string    body    **Definition**:
    Code source endpoint ID. Obtain the ID by calling the API for [querying endpoints](ListEndpointsDetails.xml). **endpoints.uuid** indicates the endpoint ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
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
  --sources.[N].type
    optional    string    body    **Definition:**
    Pipeline source type. Currently, **code** and **artifact** are supported.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --sub_hook
    optional    boolean    body    **Parameter description**:
    Whether the pipeline is triggered by a sub-pipeline.
    **Constraints**:
    N/A.
    **Value range**:
    N/A.
    **Default value**:
    N/A.
  --variables.[N].name
    optional    string    body    **Parameter description**:
    Parameter name.
    **Constraints**:
    None.
    **Value range**:
    None.
    **Default value**:
    None.
  --variables.[N].value
    optional    string    body    **Parameter description**:
    Parameter value.
    **Constraints**:
    N/A
    **Value range**:
    Max. 8192 characters.
    **Default value**:
    N/A
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline RunPipeline --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline RunPipeline --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "choose_jobs": [
      {}
    ],
    "choose_stages": [
      {}
    ],
    "description": "Version release.",
    "execution_plan_id": "value",
    "sources": [
      {
        "params": {
          "alias": "value",
          "build_params": {
            "build_type": "branch",
            "event_type": "Manual",
            "tag": "value",
            "target_branch": "master"
          },
          "change_request_ids": [
            {}
          ],
          "codehub_id": 2111679719,
          "default_branch": "master",
          "endpoint_id": "value",
          "git_type": "codehub",
          "git_url": "https://example.com/CloudPipelinezycs00001/2000.git"
        },
        "type": "code"
      }
    ],
    "sub_hook": true,
    "variables": [
      {
        "name": "dfssda",
        "value": "fsaafsd"
      }
    ]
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
hcloud CodeArtsPipeline RunPipeline --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  pipeline_run_id
    string    **Definition**:
    Pipeline run ID. The return value of the API for [starting a pipeline](RunPipeline.xml) is the pipeline run ID.
    **Value range**:
    The value consists of 32 characters, including only digits and letters.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "pipeline_run_id": "1ee78c63431f48b49cd727b49d47a4be"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
