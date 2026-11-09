# AddCaseResultFour

Set the test case result.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/versions/{{version_uri}}/testcases/{{case_uri}}/results`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --case_uri
    required    string    path    Case URI
  --version_uri
    required    string    path    Version ID
  --description
    optional    string    body    Description
  --name
    optional    string    body    Result Name
  --preparation
    optional    string    body    Prerequisites
  --release_dev
    optional    string    body    Version No.
  --result
    optional    string    body    Test Case Result
  --status
    optional    string    body    Task Status
  --steps.[N].actual_result
    optional    string    body    Step Actual Result
  --steps.[N].expect_result
    optional    string    body    Step Expected Result
  --steps.[N].result
    optional    string    body    Step Result Value
  --steps.[N].test_step
    optional    string    body    Procedure for Test Cases
  --task_result_uri
    optional    string    body    Test Suite Result URI
  --task_uri
    optional    string    body    Task URI
  --uri
    optional    string    body    Primary key
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest AddCaseResultFour --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest AddCaseResultFour --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
  "path": {
    "case_uri": "value",
    "project_id": "value",
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest AddCaseResultFour --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error;
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.uri
    string    Result URI
  result.value.name
    string    Case Result Name
  result.value.author
    string    Creator ID
  result.value.rank
    integer    Level
  result.value.result
    integer    Test Result Code
  result.value.round
    integer    Execution Batch
  result.value.preparation
    string    Prerequisites
  result.value.description
    string    Description
  result.value.region
    string    Logical Region
  result.value.steps.[N].result
    string    The result
  result.value.steps.[N].test_step
    string    Test Procedure
  result.value.steps.[N].expect_result
    string    Expected Result
  result.value.steps.[N].actual_result
    string    Actual Results
  result.value.steps.[N].result_name
    string    Test Result Name
  result.value.number
    string    Case Result No.
  result.value.author_name
    string    Creator Name
  result.value.begin_time
    string    Execution Start Time
  result.value.begin_time_timestamp
    integer    Execution Start Timestamp
  result.value.end_time
    string    Execution End Time
  result.value.end_time_timestamp
    integer    Execution End Timestamp
  result.value.creation_date
    string    Creation time
  result.value.creation_date_timestamp
    integer    Create Timestamp
  result.value.last_modified
    string    Last Modification Time
  result.value.last_modified_timestamp
    integer    Last Modification Time
  result.value.last_change_time
    string    Last Change Time
  result.value.last_change_time_timestamp
    integer    Last Change Time
  result.value.dfx_test_result
    string    DFX test result
  result.value.failure_cause
    string    Failure Cause
  result.value.parent_uri
    string    Parent node URI (branch use case URI or iteration use case URI)
  result.value.test_case_uri
    string    Branch Use Case URI
  result.value.test_case_name
    string    Case Name
  result.value.task_uri
    string    Test Task URI
  result.value.result_name
    string    Test Result
  result.value.test_result_ae
    string    Automatic execution
  result.value.executor_id
    string    Executor ID
  result.value.executor_name
    string    Executor Name
  result.value.task_id
    string    Executor Task ID
  result.value.execute_id
    string    Execution ID
  result.value.time_cost
    integer    Execution Duration
  result.value.step_txt
    string    Test Procedure
  result.value.step_expect
    string    Test Procedure Expected Result
  result.value.step_actual
    string    Actual result of the test procedure
  result.value.step_result
    string    Test Procedure Result
  result.value.release_dev
    string    Version No.
  result.value.creation_version_uri
    string    Create Version URI
  result.value.version_uri
    string    Version URI
  result.value.project_id
    string    Project ID
  result.value.report_url
    string    Execution result from the third-party system. The URL of the third-party system is returned.
  result.value.test_case_number
    string    Test Case No.
  result.value.service_type
    string    Test Type
  result.reason
    string    Content of a service failure message
  result.page_size
    integer    -
  result.page_no
    integer    -
  result.has_more
    boolean    -
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    The value is transferred by the interface invoking party. You are advised to use the UUID to ensure the uniqueness of the request.
  server_address
    string    Service address for handling the request.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "result": {
    "value": {
      "creation_date": "2025-04-22 11:10:43",
      "creation_date_timestamp": 1745291443337,
      "project_uuid": "921f36d2f72245529d33876525abcbeb",
      "time_cost": 0,
      "uri": "vd1m00010dnahh2b"
    }
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
