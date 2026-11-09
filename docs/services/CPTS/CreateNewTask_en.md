# CreateNewTask

This API is used to create a task (v3).

- Service: CPTS (CPTS)
- API Version: v1
- Request: `POST /v3/{{project_id}}/tasks`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_id_list.[N]
    required    array<integer>    body    Associated case ID list.
  --name
    required    string    body    Task name.
  --operate_mode
    required    integer    body    Task pressure test mode. Options: **0**: duration; **1**: times; **2**: hybrid. This parameter is compatible with legacy fields in earlier versions, and the fixed value is 2.
  --parallel
    required    boolean    body    Whether to execute tasks concurrently.
  --project_id
    required    integer    body    Project ID.
  --enable_full_link
    optional    boolean    body    Whether full-link pressure test is supported.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud CPTS CreateNewTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud CPTS CreateNewTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_id_list": [
      {}
    ],
    "enable_full_link": true,
    "name": "TestTask",
    "operate_mode": 2,
    "parallel": false,
    "project_id": 393862
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud CPTS CreateNewTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  code
    string    Status code.
  message
    string    Response.
  task_id
    integer    Task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "code": "SVCSTG.CPTS.0000000",
  "message": "success",
  "task_id": 294574
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
