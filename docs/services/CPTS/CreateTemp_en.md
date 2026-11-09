# CreateTemp

This API is used to create a transaction.

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v1/{{project_id}}/templates`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --name
    required    string    body    name
  --project_id
    required    integer    body    project_id
  --temp_type
    required    integer    body    temp_type
  --contents.[N]
    optional    array<object>    body    contents
  --description
    optional    string    body    description
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS CreateTemp --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateTemp --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "contents": [
      {}
    ],
    "description": "value",
    "name": "testTemp",
    "project_id": 1,
    "temp_type": 0
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS CreateTemp --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples

### Successful response example (HTTP 201)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "temp_info": {
    "contents": [],
    "description": "",
    "enable_pre": false,
    "for_loop_params": [],
    "id": 121242,
    "logic_controller": {
      "condition": null,
      "for_loop_params": null
    },
    "name": "transaction_test",
    "project_id": 208848,
    "temp_type": 0,
    "variables": null
  }
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
