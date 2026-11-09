# UpdateProject

This API is used to modify a project.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/test-suites/{{test_suite_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS UpdateProject --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateProject --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "description": "description",
    "external_params": "value",
    "id": 1,
    "name": "ProjectTest",
    "source": 0,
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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS UpdateProject --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
