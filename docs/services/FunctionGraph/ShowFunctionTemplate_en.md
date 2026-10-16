# ShowFunctionTemplate

This API is used to query a specified function template.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/templates/{{template_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --template_id
    required    string    path    Template ID.
```

## Examples

```bash
hcloud FunctionGraph ShowFunctionTemplate --cli-profile=profileName --project_id=value --template_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  id
    string    Template ID.
  type
    integer    Template type.
  title
    string    Template title.
  template_name
    string    Template name.
  description
    string    Template description.
  runtime
    string    Template runtime.
  handler
    string    Template handler.
  code_type
    string    Code type.
  code
    string    Code file.
  timeout
    integer    Maximum duration the function can be executed. Value range: 3s–259,200s.
  memory_size
    integer    Memory size.
  trigger_metadata_list.[N].trigger_name
    string    Trigger name.
  trigger_metadata_list.[N].trigger_type
    string    Trigger type.
  trigger_metadata_list.[N].event_type
    string    Event type.
  trigger_metadata_list.[N].event_data
    string    Event data.
  temp_detail.input
    string    Template input.
  temp_detail.output
    string    Template output.
  temp_detail.warning
    string    Warning.
  user_data
    string    User data.
  encrypted_user_data
    string    Encrypted user data.
  dependencies.[N]
    array<string>    Dependencies required by the template.
  scene
    string    Template application scenarios.
  service
    string    Cloud service associated with the template.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "xxxxx",
  "code_type": "inline",
  "dependencies": [],
  "description": "access service with http.",
  "encrypted_user_data": "",
  "handler": "index.handler",
  "id": "d3aa6e4c-xxxx-xxxx-9c09-5c50c4xxxxxx",
  "memory_size": 256,
  "runtime": "PHP7.3",
  "scene": "basic_function_usage",
  "service": "FunctionGraph",
  "temp_detail": {
    "input": "None",
    "output": "execution succeed: Return to access service information through http/https,",
    "warning": "1. configure the serveraddress environment variables."
  },
  "template_name": "access-service-with-http-php",
  "timeout": 30,
  "title": "access-service-with-http",
  "trigger_metadata_list": [],
  "type": 1,
  "user_data": ""
}
```
### Error response example (HTTP 404)

```json
{
  "error_code": "FSS.1059",
  "error_msg": "The function template does not exist."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
