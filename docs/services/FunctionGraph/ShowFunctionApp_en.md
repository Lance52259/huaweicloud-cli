# ShowFunctionApp

This API is used to query application details.

- Service: FunctionGraph (FunctionGraph)
- API Version: v2
- Request: `GET /v2/{{project_id}}/fgs/applications/{{id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --id
    required    string    path    Application ID.
```

## Examples

```bash
hcloud FunctionGraph ShowFunctionApp --cli-profile=profileName --project_id=value --id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  name
    string    Application name.
  last_modified_time
    integer    Last modification time.
  stack_resources.physical_resource_id
    string    Physical resource ID.
  stack_resources.physical_resource_name
    string    Physical resource name.
  stack_resources.logical_resource_name
    string    Logical resource name.
  stack_resources.logical_resource_type
    string    Logical resource type.
  stack_resources.resource_status
    string    Resource status.
  stack_resources.status_message
    string    Status information.
  stack_resources.href
    string    Hyperlink.
  stack_resources.display_name
    string    Cloud service name.
  status
    string    Application status.
  stack_name
    string    Resource stack name.
  stack_id
    string    Resource stack ID.
  repo_name
    string    Repository name.
  description
    string    Application description.
  repo.https_url
    string    HTTP address.
  repo.web_url
    string    Repository link.
  repo.repo_status
    string    Repository status.
  repo.error_msg
    string    Error message.
  repo.project_id
    string    Project ID.
  pipeline_id
    string    Pipeline ID.
  project_id
    string    Project ID.
  apig_url
    string    Invocation URL.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "description": "test for function application.",
  "last_modified_time": 1699356705515,
  "name": "testApplication",
  "project_id": "c53626012ba84727b938ca8bf03108ef",
  "repo": {},
  "repo_name": "",
  "stack_name": "",
  "stack_resources": null,
  "status": "repoFail"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
