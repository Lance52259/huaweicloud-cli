# CreatePipelineByTemplate

Quickly Creating Pipelines and Tasks in Pipelines Based on Templates

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `POST /v3/templates/task`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --flow.{*}.{*}
    required    string    body    **Definition:**
    Orchestration flow details, which describe the serial and parallel jobs in each stage of a pipeline. The value is of the map type. **key** is the stage name. By default, the first stage is ** initial**, the last stage is **final**, and other stage are identified by *state_number*. **value** indicates jobs in a stage
    (identified by **Task_ number**), as well as the identifiers of subsequent stages to be executed. This field is one of the basic orchestration data of the pipeline. You are advised to obtain the data based on the template creation API on the pipeline page.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --states.{*}.display_name
    required    string    body    Job name displayed on the pipeline page.
  --states.{*}.dsl_method
    required    string    body    Types of jobs that can be mounted to a pipeline.
  --states.{*}.execution_mode
    required    string    body    This parameter controls the execution mode of jobs in a stage. If **type** is **task**, the value of **execution_mode** is null. If **type** is **stage**, the value of **execution_mode** can be **parallel** or **serial**.
  --states.{*}.is_execute
    required    boolean    body    Whether to execute
  --states.{*}.is_manual_execution
    required    boolean    body    Whether to manually execute the job.
  --states.{*}.is_show_codehub_url
    required    boolean    body    Whether to display the code repository URL.
  --states.{*}.job_id
    required    string    body    ID of the executed job.
  --states.{*}.job_name
    required    string    body    Name of the executed job.
  --states.{*}.job_parameter_validate
    required    boolean    body    Whether to verify job parameters.
  --states.{*}.module_or_template_id
    required    string    body    Template job ID.
  --states.{*}.module_or_template_name
    required    string    body    Template job name.
  --states.{*}.name
    required    string    body    Job name.
  --states.{*}.parameters.{*}
    required    object    body    Job parameter. The value is of the map type.
  --states.{*}.project_id
    required    string    body    ID of the project to which the job belongs.
  --states.{*}.type
    required    string    body    Job type.
  --workflow.name
    required    string    body    **Definition:**
    Pipeline name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.parameter.[N].description
    required    string    body    **Definition:**
    Pipeline parameter description.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.parameter.[N].is_default
    required    boolean    body    **Definition:**
    Whether the parameter is a default parameter.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter is a default parameter.
    - **false**: The parameter is not a default parameter.
    **Default value**:
    N/A
  --workflow.parameter.[N].is_static
    required    boolean    body    **Definition:**
    Whether the parameter is static.
    **Constraints**:
    N/A
    **Value range**:
    - **true**: The parameter is a static parameter.
    - **false**: The parameter is not a static parameter.
    **Default value**:
    N/A
  --workflow.parameter.[N].name
    required    string    body    **Definition:**
    Pipeline parameter name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.parameter.[N].param_type
    required    string    body    **Definition:**
    Pipeline parameter type.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.parameter.[N].value
    required    string    body    **Definition:**
    Pipeline parameter value.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.project_id
    required    string    body    **Definition:**
    Project ID.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.project_name
    required    string    body    **Definition:**
    Project name.
    **Constraints**:
    N/A
    **Value range**:
    N/A
    **Default value**:
    N/A
  --workflow.source.[N].branch
    required    string    body    Triggered branch.
  --workflow.source.[N].branch_list.[N]
    required    array<string>    body    Branch list.
  --workflow.source.[N].branches.[N]
    required    array<string>    body    Triggered branch
  --workflow.source.[N].codehub_id
    required    string    body    Source code repository ID.
  --workflow.source.[N].codehub_name
    required    string    body    Source code repository name.
  --workflow.source.[N].disable
    required    boolean    body    Whether to discard
  --workflow.source.[N].git_url
    required    string    body    SSH address of the source code repository.
  --workflow.source.[N].hook_flag
    required    boolean    body    Whether to enable the function of triggering pipeline execution.
  --workflow.source.[N].init_id
    required    string    body    Initialization ID.
  --workflow.source.[N].scm_type
    required    string    body    Source code repository type.
  --workflow.source.[N].web_url
    required    string    body    URL of the source code repository homepage.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline CreatePipelineByTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplate --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "flow": {
      "{*}": {
        "{*}": "value"
      }
    },
    "states": {
      "{*}": {
        "display_name": "value",
        "dsl_method": "value",
        "execution_mode": "value",
        "is_execute": true,
        "is_manual_execution": true,
        "is_show_codehub_url": true,
        "job_id": "value",
        "job_name": "value",
        "job_parameter_validate": true,
        "module_or_template_id": "value",
        "module_or_template_name": "value",
        "name": "value",
        "parameters": {
          "{*}": "value"
        },
        "project_id": "value",
        "type": "value"
      }
    },
    "workflow": {
      "name": "value",
      "parameter": [
        {
          "description": "value",
          "is_default": true,
          "is_static": true,
          "name": "value",
          "param_type": "value",
          "value": "value"
        }
      ],
      "project_id": "value",
      "project_name": "value",
      "source": [
        {
          "branch": "value",
          "branch_list": [
            {}
          ],
          "branches": [
            {}
          ],
          "codehub_id": "value",
          "codehub_name": "value",
          "disable": true,
          "git_url": "value",
          "hook_flag": true,
          "init_id": "value",
          "scm_type": "value",
          "web_url": "value"
        }
      ]
    }
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline CreatePipelineByTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "task_id": "eafaff0bf9094d3d8456d13dddf67b40"
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "DEVCP.00000001",
  "error_msg": "The format of message is error"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
