# CreateVariable

This API is used to create a variable.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/variables/{{test_suite_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --test_suite_id
    required    integer    path    Test project ID.
  --[N]
    required    object    body    -
  --[N].id
    required    integer    body    id
  --[N].is_quoted
    required    boolean    body    Reference status
  --[N].name
    required    string    body    name
  --[N].variable.[N]
    required    array<object>    body    variable
  --[N].variable_type
    required    integer    body    variable_type
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS CreateVariable --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateVariable --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "id": 1,
    "is_quoted": true,
    "name": "varTest",
    "variable": [
      {}
    ],
    "variable_type": 1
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
hcloud CPTS CreateVariable --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "json": {
    "variable_id": 44245
  },
  "message": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
