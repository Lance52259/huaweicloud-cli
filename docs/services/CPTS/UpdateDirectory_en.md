# UpdateDirectory

This API is used to modify a directory.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `PUT /v1/{{project_id}}/test-suites/{{test_suite_id}}/directory/{{directory_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --directory_id
    required    integer    path    Directory ID.
  --test_suite_id
    required    integer    path    Test project ID.
  --UpdateDirectoryRequestBody
    required    object    body    -
  --name
    required    string    body    Directory name.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS UpdateDirectory --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS UpdateDirectory --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "UpdateDirectoryRequestBody": "value",
    "name": "test-dic"
  },
  "path": {
    "directory_id": 1,
    "project_id": "value",
    "test_suite_id": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS UpdateDirectory --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
