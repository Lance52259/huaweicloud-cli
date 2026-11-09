# AddTestCaseResultLog

Initialize the execution record of the test case.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/versions/{{version_uri}}/testcases/{{case_uri}}/results/init`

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
  --release_dev
    optional    string    body    Version No.
```

## Examples

```bash
hcloud Cloudtest AddTestCaseResultLog --cli-profile=profileName --project_id=value --case_uri=value --version_uri=value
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
      "author": "7f1b6e97a4754d9cb7f3022770c679bb",
      "name": "Result2025-04-22",
      "parent_uri": "vd1t00010dna6qlv",
      "region": "cn-north-4",
      "release_dev": "",
      "round": 0,
      "test_case_uri": "vd1t00010dna6qln",
      "time_cost": 0,
      "uri": "vd1u00010dncefsp",
      "version_uri": "vd1t00010chmc3ir"
    }
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
