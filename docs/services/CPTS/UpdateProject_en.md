# UpdateProject

This API is used to modify a project.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/test-suites/{{test_suite_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --test_suite_id
    required    integer    path    Test project ID.
  --id
    required    integer    body    id
  --name
    required    string    body    name
  --description
    optional    string    body    description
  --external_params
    optional    object    body    external_params
  --source
    optional    integer    body    source
  --variables_no_file.[N]
    optional    array<string>    body    variables_no_file
```

## Examples

1. Run `hcloud CPTS UpdateProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateProject --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "description": "value",
    "external_params": "value",
    "id": 1,
    "name": "value",
    "source": 1,
    "variables_no_file": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

```bash
hcloud CPTS UpdateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
