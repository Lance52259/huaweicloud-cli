# ShowCaseResult

Querying Test Case Results

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/versions/{{version_uri}}/testcases/{{case_uri}}/results/batch-query`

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
  --page_no
    optional    integer    body    Number of current pages
  --page_size
    optional    integer    body    Number of records per page
  --release_dev
    optional    string    body    Version No.
  --sort_field
    optional    string    body    Sorting field
  --sort_type
    optional    string    body    Sorting Type
  --task_id
    optional    string    body    Execution ID.
  --task_uri
    optional    string    body    Test Task URI
  --uri
    optional    string    body    Result URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowCaseResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowCaseResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "page_no": 1,
    "page_size": 10,
    "release_dev": "1.0.1",
    "sort_field": "name",
    "sort_type": "desc",
    "task_id": "8r89rwq4q",
    "task_uri": "8r89rwq4q",
    "uri": "004t8dtr4e61"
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
hcloud Cloudtest ShowCaseResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.[N].uri
    string    Result URI
  result.value.[N].name
    string    Case Result Name
  result.value.[N].author
    string    Creator ID
  result.value.[N].rank
    integer    Level
  result.value.[N].result
    integer    Test Result Code
  result.value.[N].round
    integer    Execution Batch
  result.value.[N].preparation
    string    Prerequisites
  result.value.[N].description
    string    Description
  result.value.[N].region
    string    Logical Region
  result.value.[N].steps.[N].result
    string    The result
  result.value.[N].steps.[N].test_step
    string    Test Procedure
  result.value.[N].steps.[N].expect_result
    string    Expected Result
  result.value.[N].steps.[N].actual_result
    string    Actual Results
  result.value.[N].steps.[N].result_name
    string    Test Result Name
  result.value.[N].number
    string    Case Result No.
  result.value.[N].author_name
    string    Creator Name
  result.value.[N].begin_time
    string    Execution Start Time
  result.value.[N].begin_time_timestamp
    integer    Execution Start Timestamp
  result.value.[N].end_time
    string    Execution End Time
  result.value.[N].end_time_timestamp
    integer    Execution End Timestamp
  result.value.[N].creation_date
    string    Creation time
  result.value.[N].creation_date_timestamp
    integer    Create Timestamp
  result.value.[N].last_modified
    string    Last Modification Time
  result.value.[N].last_modified_timestamp
    integer    Last Modification Time
  result.value.[N].last_change_time
    string    Last Change Time
  result.value.[N].last_change_time_timestamp
    integer    Last Change Time
  result.value.[N].dfx_test_result
    string    DFX test result
  result.value.[N].failure_cause
    string    Failure Cause
  result.value.[N].parent_uri
    string    Parent node URI (branch use case URI or iteration use case URI)
  result.value.[N].test_case_uri
    string    Branch Use Case URI
  result.value.[N].test_case_name
    string    Case Name
  result.value.[N].task_uri
    string    Test Task URI
  result.value.[N].result_name
    string    Test Result
  result.value.[N].test_result_ae
    string    Automatic execution
  result.value.[N].executor_id
    string    Executor ID
  result.value.[N].executor_name
    string    Executor Name
  result.value.[N].task_id
    string    Executor Task ID
  result.value.[N].execute_id
    string    Execution ID
  result.value.[N].time_cost
    integer    Execution Duration
  result.value.[N].step_txt
    string    Test Procedure
  result.value.[N].step_expect
    string    Test Procedure Expected Result
  result.value.[N].step_actual
    string    Actual result of the test procedure
  result.value.[N].step_result
    string    Test Procedure Result
  result.value.[N].release_dev
    string    Version No.
  result.value.[N].creation_version_uri
    string    Create Version URI
  result.value.[N].version_uri
    string    Version URI
  result.value.[N].project_id
    string    Project ID
  result.value.[N].report_url
    string    Execution result from the third-party system. The URL of the third-party system is returned.
  result.value.[N].test_case_number
    string    Test Case No.
  result.value.[N].service_type
    string    Test Type
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
  result.page_size
    integer    Number of records displayed on each page
  result.page_no
    integer    Page Number
  result.has_more
    boolean    Is there any more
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
    "page_no": 1,
    "page_size": 15,
    "total": 3,
    "value": [
      {
        "author": "xxx",
        "description": "\u003cp\u003exxx\u003c/p\u003e",
        "end_time": "2024-10-16 04:34:48",
        "end_time_timestamp": 1729049688000,
        "last_change_time": "2024-10-16 11:34:26",
        "last_change_time_timestamp": 1729074866000,
        "last_modified": "2024-10-16 11:34:48",
        "last_modified_timestamp": 1729074888000,
        "name": "Result2024-10-16",
        "parent_uri": "v91i0000vuh3l3ne",
        "region": "cn-north-7",
        "result": 2,
        "result_name": "To be checked",
        "step_actual": "[\"\"]",
        "step_expect": "[\"\"]",
        "step_result": "[\"2\"]",
        "step_txt": "[\"\"]",
        "steps": [
          {
            "actual_result": "",
            "expect_result": "",
            "result": "2",
            "result_name": "To be checked",
            "test_step": ""
          }
        ],
        "test_case_name": "test",
        "test_case_uri": "v91i0000vuh3l3ne",
        "time_cost": 0,
        "uri": "v91o0000vuiikclv",
        "version_uri": "v91k0000vue4uj1s"
      },
      {
        "author": "xx",
        "end_time": "2024-10-16 04:34:23",
        "end_time_timestamp": 1729049663000,
        "last_change_time": "2024-10-16 11:34:19",
        "last_change_time_timestamp": 1729074859000,
        "last_modified": "2024-10-16 11:34:22",
        "last_modified_timestamp": 1729074862000,
        "name": "Result2024-10-16",
        "parent_uri": "v91i0000vuh3l3ne",
        "region": "cn-north-7",
        "result": 1,
        "result_name": "fail",
        "step_actual": "[\"\"]",
        "step_expect": "[\"\"]",
        "step_result": "[\"1\"]",
        "step_txt": "[\"\"]",
        "steps": [
          {
            "actual_result": "",
            "expect_result": "",
            "result": "1",
            "result_name": "fail",
            "test_step": ""
          }
        ],
        "test_case_name": "test",
        "test_case_uri": "v91i0000vuh3l3ne",
        "time_cost": 0,
        "uri": "v91o0000vuiik5rg",
        "version_uri": "v91k0000vue4uj1s"
      },
      {
        "author": "xxx",
        "description": "\u003cp\u003e1\u003c/p\u003e",
        "end_time": "2024-10-16 04:34:13",
        "end_time_timestamp": 1729049653000,
        "last_change_time": "2024-10-16 11:34:05",
        "last_change_time_timestamp": 1729074845000,
        "last_modified": "2024-10-16 11:34:13",
        "last_modified_timestamp": 1729074853000,
        "name": "Result2024-10-16",
        "parent_uri": "v91i0000vuh3l3ne",
        "region": "cn-north-7",
        "result": 0,
        "result_name": "Success",
        "step_actual": "[\"\"]",
        "step_expect": "[\"\"]",
        "step_result": "[\"0\"]",
        "step_txt": "[\"\"]",
        "steps": [
          {
            "actual_result": "",
            "expect_result": "",
            "result": "0",
            "result_name": "Success",
            "test_step": ""
          }
        ],
        "test_case_name": "test",
        "test_case_uri": "v91i0000vuh3l3ne",
        "time_cost": 0,
        "uri": "v9220000vuiijnmi",
        "version_uri": "v91k0000vue4uj1s"
      }
    ]
  },
  "status": "success"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
