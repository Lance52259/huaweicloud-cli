# ListTemplates

This interface is used to query the template list. Pagination query is supported. Fuzzy query by template name is supported.

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v3/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --is_build_in
    required    string    query    Built-in Template
  --template_type
    required    string    query    Template type.
  --asc
    optional    string    query    Indicates whether the sequence is positive.
  --limit
    optional    integer    query    Number of records displayed on each page
  --name
    optional    string    query    Template name. The matching rule is fuzzy match.
  --offset
    optional    integer    query    Indicates the offset from which the query starts. The value of offset is greater than or equal to 0.
  --sort
    optional    string    query    Sorting Field
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CodeArtsPipeline ListTemplates --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CodeArtsPipeline ListTemplates --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "asc": "value",
    "is_build_in": "value",
    "limit": 1,
    "name": "value",
    "offset": 1,
    "sort": "value",
    "template_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CodeArtsPipeline ListTemplates --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  content
    array    Template data, which is of the list type.
  content.can_delete
    boolean    Whether it can be deleted.
  content.can_update
    boolean    Whether it can be modified.
  content.create_time
    string    Creation time.
  content.description
    string    Template description.
  content.domain_id
    string    Tenant ID.
  content.domain_name
    string    Tenant name.
  content.flow
    object    Flow orchestration details, which describe the serial and parallel relationships of jobs in each stage of a pipeline. A **Map** type value, key indicates the stage name. By default, the first stage is **initial**, the last stage is **final**, and other stages are identified by **state_digit**. The value is the ID of the task (identified by **Task_digit**) in the stage and the ID of the subsequent stage. This field is one of the basic orchestration data of a pipeline. It is advised to obtain the value from the template-based creation API on the pipeline web UI.
  content.flow.{*}
    object    -
  content.flow.{*}.{*}
    string    -
  content.is_build_in
    boolean    Whether the template is a built-in template or not.
  content.is_watch
    boolean    Whether to follow.
  content.last_modify_time
    string    Modification time.
  content.need_hub
    boolean    Whether a code repository is required.
  content.parameter
    array    Template parameter.
  content.parameter.constraints
    array    Data of the **Array** type.
  content.parameter.constraints.errormsg
    string    Verification failure description.
  content.parameter.constraints.type
    string    Verification rule type.
  content.parameter.constraints.value
    string    Verification rule.
  content.parameter.description
    string    Pipeline parameter description.
  content.parameter.display_name
    string    Pipeline parameter display name.
  content.parameter.display_type
    string    Pipeline parameter display type.
  content.parameter.is_default
    boolean    Whether it is a default parameter.
  content.parameter.is_static
    boolean    Whether it is a static parameter.
  content.parameter.limits
    array    Data of the **Array** type.
  content.parameter.limits.disable
    string    Whether it is discarded.
  content.parameter.limits.displayname
    string    Language display name.
  content.parameter.limits.id
    string    Policy ID.
  content.parameter.limits.language
    string    Scanning language.
  content.parameter.limits.name
    string    Language name.
  content.parameter.name
    string    Pipeline parameter name.
  content.parameter.paramtype
    string    Pipeline parameter type.
  content.parameter.required
    string    Whether the parameter is mandatory.
  content.parameter.value
    string    Pipeline parameter value.
  content.parameter.visible
    string    Whether the parameter is visible.
  content.project_id
    string    Project ID.
  content.project_name
    string    Project name.
  content.region
    string    The region of the system template is Cloud Pipeline. The region of the custom template is the actual region.
  content.states
    object    State orchestration details. It is a **Map** type value. This field is one of the basic orchestration data of a pipeline. It is advised to obtain the value from the template-based creation API on the pipeline web UI.
  content.states.{*}
    string    -
  content.states.{*}.display_name
    string    Job name displayed on the pipeline page.
  content.states.{*}.dsl_method
    string    Types of jobs that can be mounted to a pipeline.
  content.states.{*}.execution_mode
    string    This parameter controls the execution mode of jobs in a stage. If **type** is **task**, the value of **execution_mode** is null. If **type** is **stage**, the value of **execution_mode** can be **parallel** or **serial**.
  content.states.{*}.is_execute
    boolean    Whether to execute
  content.states.{*}.is_manual_execution
    boolean    Whether to manually execute the job.
  content.states.{*}.is_show_codehub_url
    boolean    Whether to display the code repository URL.
  content.states.{*}.job_id
    string    ID of the executed job.
  content.states.{*}.job_name
    string    Name of the executed job.
  content.states.{*}.job_parameter_validate
    boolean    Whether to verify job parameters.
  content.states.{*}.module_or_template_id
    string    Template job ID.
  content.states.{*}.module_or_template_name
    string    Template job name.
  content.states.{*}.name
    string    Job name.
  content.states.{*}.parameters
    object    Job parameter. The value is of the map type.
  content.states.{*}.parameters.{*}
    object    -
  content.states.{*}.project_id
    string    ID of the project to which the job belongs.
  content.states.{*}.type
    string    Job type.
  content.template_id
    string    Template ID.
  content.template_name
    string    Template name.
  content.template_type
    string    Template type.
  content.template_url
    string    Template editing URL.
  content.user_id
    string    User ID.
  content.user_name
    string    User name.
  page_number
    integer    Page number.
  page_size
    integer    Number of records displayed on each page.
  total
    integer    **Definition:**
    Total number of items.
    **Value range**:
    The value is no less than **0**.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "content": [
    {
      "$ref": "#/definitions/TemplateView/example"
    }
  ],
  "page_number": 1,
  "page_size": 10,
  "total": 1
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
