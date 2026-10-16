# ShowTemplateDetail

Querying Template Details

- Service: CodeArtsPipeline (CodeArtsPipeline)
- API Version: v2
- Request: `GET /v3/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --template_id
    required    string    path    The template ID.
  --template_type
    required    string    query    Template type.
  --source
    optional    string    query    API callers
```

## Examples

```bash
hcloud CodeArtsPipeline ShowTemplateDetail --cli-profile=profileName --template_id=value --template_type=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  create_time
    string    Creation time.
  description
    string    Template description.
  domain_id
    string    Tenant ID.
  domain_name
    string    Tenant name.
  flow
    object    Flow orchestration details, which describe the serial and parallel relationships of jobs in each stage of a pipeline. A **Map** type value, key indicates the stage name. By default, the first stage is **initial**, the last stage is **final**, and other stages are identified by **state_digit**. The value is the ID of the task (identified by **Task_digit**) in the stage and the ID of the subsequent stage. This field is one of the basic orchestration data of a pipeline. It is advised to obtain the value from the template-based creation API on the pipeline web UI.
  flow.{*}
    object    -
  flow.{*}.{*}
    string    -
  is_build_in
    boolean    Whether the template is a built-in template or not.
  is_watch
    boolean    Whether it is followed.
  last_modify_time
    string    Modification time.
  parameter
    array    Template parameter.
  parameter.constraints
    array    Data of the **Array** type.
  parameter.constraints.errormsg
    string    Verification failure description.
  parameter.constraints.type
    string    Verification rule type.
  parameter.constraints.value
    string    Verification rule.
  parameter.description
    string    Pipeline parameter description.
  parameter.display_name
    string    Pipeline parameter display name.
  parameter.display_type
    string    Pipeline parameter display type.
  parameter.is_default
    boolean    Whether it is a default parameter.
  parameter.is_static
    boolean    Whether it is a static parameter.
  parameter.limits
    array    Data of the **Array** type.
  parameter.limits.disable
    string    Whether it is discarded.
  parameter.limits.displayname
    string    Language display name.
  parameter.limits.id
    string    Policy ID.
  parameter.limits.language
    string    Scanning language.
  parameter.limits.name
    string    Language name.
  parameter.name
    string    Pipeline parameter name.
  parameter.paramtype
    string    Pipeline parameter type.
  parameter.required
    string    Whether the parameter is mandatory.
  parameter.value
    string    Pipeline parameter value.
  parameter.visible
    string    Whether the parameter is visible.
  project_id
    string    Project ID.
  project_name
    string    Project name.
  region
    string    Region
  states
    object    State orchestration details. It is a **Map** type value. This field is one of the basic orchestration data of a pipeline. It is advised to obtain the value from the template-based creation API on the pipeline web UI.
  states.{*}
    string    -
  states.{*}.display_name
    string    Job name displayed on the pipeline page.
  states.{*}.dsl_method
    string    Types of jobs that can be mounted to a pipeline.
  states.{*}.execution_mode
    string    This parameter controls the execution mode of jobs in a stage. If **type** is **task**, the value of **execution_mode** is null. If **type** is **stage**, the value of **execution_mode** can be **parallel** or **serial**.
  states.{*}.is_execute
    boolean    Whether to execute
  states.{*}.is_manual_execution
    boolean    Whether to manually execute the job.
  states.{*}.is_show_codehub_url
    boolean    Whether to display the code repository URL.
  states.{*}.job_id
    string    ID of the executed job.
  states.{*}.job_name
    string    Name of the executed job.
  states.{*}.job_parameter_validate
    boolean    Whether to verify job parameters.
  states.{*}.module_or_template_id
    string    Template job ID.
  states.{*}.module_or_template_name
    string    Template job name.
  states.{*}.name
    string    Job name.
  states.{*}.parameters
    object    Job parameter. The value is of the map type.
  states.{*}.parameters.{*}
    object    -
  states.{*}.project_id
    string    ID of the project to which the job belongs.
  states.{*}.type
    string    Job type.
  template_id
    string    Template ID.
  template_name
    string    Template name.
  template_type
    string    Template type.
  user_id
    string    User ID.
  user_name
    string    User name.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "Deploy a Spring Boot JAR package on a host and start the service.",
  "domain_id": "",
  "domain_name": "",
  "flow": null,
  "is_build_in": true,
  "is_watch": false,
  "parameter": [
    {
      "$ref": "#/definitions/TemplateParam/example"
    }
  ],
  "project_id": null,
  "project_name": null,
  "region": "{region}",
  "states": null,
  "template_id": "6efb0b24e2e9489eb0e53ee12904a19e",
  "template_name": "Deploy a Spring Boot Application",
  "template_type": "deployMan",
  "template_url": "https://example.com/workflow/edit/f1dc5d4081aa4f09aac716dbca803b93",
  "user_id": "",
  "user_name": ""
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
