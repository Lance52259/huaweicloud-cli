# ListFunctionTemplate

This API is used to query function templates.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/templates`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --ispublic
    optional    string    query    Indicates whether the template is public.
  --marker
    optional    string    query    Start position of the current query. The default value is 0.
  --maxitems
    optional    string    query    Maximum number of templates obtained in each query.
  --runtime
    optional    string    query    Runtime template.
  --scene
    optional    string    query    Scenario template.
  --service
    optional    string    query    Cloud service template.
```

## Examples

1. Run `hcloud FunctionGraph ListFunctionTemplate --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud FunctionGraph ListFunctionTemplate --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "ispublic": "value",
    "marker": "value",
    "maxitems": "value",
    "runtime": "value",
    "scene": "value",
    "service": "value"
  }
}
```

```bash
hcloud FunctionGraph ListFunctionTemplate --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  func_templates.[N].id
    string    Template ID.
  func_templates.[N].type
    integer    Template type.
  func_templates.[N].title
    string    Template title.
  func_templates.[N].template_name
    string    Template name.
  func_templates.[N].description
    string    Template description.
  func_templates.[N].runtime
    string    Template runtime.
  func_templates.[N].handler
    string    Template handler.
  func_templates.[N].code_type
    string    Code type.
  func_templates.[N].code
    string    Code file.
  func_templates.[N].timeout
    integer    Maximum duration the function can be executed. Value range: 3s–259,200s.
  func_templates.[N].memory_size
    integer    Memory size.
  func_templates.[N].trigger_metadata_list.[N].trigger_name
    string    Trigger name.
  func_templates.[N].trigger_metadata_list.[N].trigger_type
    string    Trigger type.
  func_templates.[N].trigger_metadata_list.[N].event_type
    string    Event type.
  func_templates.[N].trigger_metadata_list.[N].event_data
    string    Event data.
  func_templates.[N].temp_detail.input
    string    Template input.
  func_templates.[N].temp_detail.output
    string    Template output.
  func_templates.[N].temp_detail.warning
    string    Warning.
  func_templates.[N].user_data
    string    User data.
  func_templates.[N].encrypted_user_data
    string    Encrypted user data.
  func_templates.[N].dependencies.[N]
    array<string>    Dependencies required by the template.
  func_templates.[N].scene
    string    Template application scenarios.
  func_templates.[N].service
    string    Cloud service associated with the template.
  next_marker
    integer    Next read location.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "func_templates": [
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
  ],
  "next_marker": 1
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
