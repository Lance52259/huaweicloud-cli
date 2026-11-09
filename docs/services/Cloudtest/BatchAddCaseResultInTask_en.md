# BatchAddCaseResultInTask

Set test case results in batches under a task

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/versions/{{version_uri}}/task/testcases/results`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_uri
    required    string    path    Version URI
  --isAsyn
    optional    boolean    body    Whether to execute asynchronously
  --result.description
    optional    string    body    Description
  --result.name
    optional    string    body    Result Name
  --result.preparation
    optional    string    body    Prerequisites
  --result.release_dev
    optional    string    body    Version No.
  --result.result
    optional    string    body    Test Case Result
  --result.status
    optional    string    body    Task Status
  --result.steps.[N].actual_result
    optional    string    body    Step Actual Result
  --result.steps.[N].expect_result
    optional    string    body    Step Expected Result
  --result.steps.[N].result
    optional    string    body    Step Result Value
  --result.steps.[N].test_step
    optional    string    body    Procedure for Test Cases
  --result.task_result_uri
    optional    string    body    Test Suite Result URI
  --result.task_uri
    optional    string    body    Task URI
  --result.uri
    optional    string    body    Primary key
  --task_result_uri
    optional    string    body    Test Suite Result URI
  --task_uri
    optional    string    body    Task URI
  --test_case_uris.[N]
    optional    array<string>    body    test case uri
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest BatchAddCaseResultInTask --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest BatchAddCaseResultInTask --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "isAsyn": true,
    "result": {
      "description": "Description",
      "name": "Result2022-04-15",
      "preparation": "Prerequisites",
      "release_dev": "1.0.1",
      "result": "0",
      "status": "1",
      "steps": [
        {
          "actual_result": "0",
          "expect_result": "2",
          "result": "1",
          "test_step": "Procedure for Test Cases"
        }
      ],
      "task_result_uri": "v9040000tng5selo",
      "task_uri": "v9040000tnlrtsli",
      "uri": "v9040000tl04ks4b"
    },
    "task_result_uri": "v9040000tng5selo",
    "task_uri": "00atbksgsn5",
    "test_case_uris": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest BatchAddCaseResultInTask --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  
    string    -
```

## Output Examples

### Successful response example (HTTP 200)

```json
"string"
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
