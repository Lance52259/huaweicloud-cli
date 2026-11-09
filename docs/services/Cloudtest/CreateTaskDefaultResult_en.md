# CreateTaskDefaultResult

Initialize the test task execution record

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_id}}/tasks/{{task_uri}}/results/init`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --task_uri
    required    string    path    Task URI
  --is_query
    optional    boolean    body    Indicates whether to query only but not initialize (if not)
  --release_dev
    optional    string    body    Version information
  --version_uri
    optional    string    body    Branch/Iteration URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreateTaskDefaultResult --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreateTaskDefaultResult --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "is_query": false,
    "release_dev": "1.0.1",
    "version_uri": "001talvnd09"
  },
  "path": {
    "project_id": "value",
    "task_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest CreateTaskDefaultResult --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    total
  result.value.flag
    boolean    sign
  result.value.uri
    string    URI
  result.value.task_result_vo.uri
    string    RESULT URI
  result.value.task_result_vo.name
    string    task name
  result.value.task_result_vo.task_uri
    string    task uri
  result.value.task_result_vo.description
    string    description
  result.value.task_result_vo.owner
    string    owner
  result.value.task_result_vo.owner_name
    string    owner name
  result.value.task_result_vo.release_dev
    string    Release Version Number
  result.value.task_result_vo.version_uri
    string    Branch/Iteration URI
  result.value.task_result_vo.creator
    string    Creator Id
  result.value.task_result_vo.creator_name
    string    Creator Name
  result.value.task_result_vo.create_time
    string    Creation time
  result.value.task_result_vo.create_time_timestamp
        Create Timestamp
  result.value.task_result_vo.updator
    string    Updated by
  result.value.task_result_vo.updator_name
    string    Updated by
  result.value.task_result_vo.update_time
    string    Updated by
  result.value.task_result_vo.update_time_timestamp
        Update Timestamp
  result.value.task_result_vo.start_time
    string    Start Time
  result.value.task_result_vo.start_time_timestamp
        Start Timestamp
  result.value.task_result_vo.end_time
    string    end time
  result.value.task_result_vo.end_time_timestamp
        end timestamp
  result.value.task_result_vo.result_code
        result code
  result.value.task_result_vo.result_name
    string    result name
  result.value.task_result_vo.finish_flg
        Indicates whether the test task is complete. The options are as follows 0 not complete 1 complete.
  result.value.task_result_vo.project_uuid
    string    project id
  result.value.update_case_uri_list.[N]
    array<string>    update testcase
  result.value.test_case_result_list.[N].uri
    string    Result URI
  result.value.test_case_result_list.[N].name
    string    Case Result Name
  result.value.test_case_result_list.[N].author
    string    Creator ID
  result.value.test_case_result_list.[N].rank
    integer    Level
  result.value.test_case_result_list.[N].result
    integer    Test Result Code
  result.value.test_case_result_list.[N].round
    integer    Execution Batch
  result.value.test_case_result_list.[N].preparation
    string    Prerequisites
  result.value.test_case_result_list.[N].description
    string    Description
  result.value.test_case_result_list.[N].region
    string    Logical Region
  result.value.test_case_result_list.[N].steps.[N].result
    string    The result
  result.value.test_case_result_list.[N].steps.[N].test_step
    string    Test Procedure
  result.value.test_case_result_list.[N].steps.[N].expect_result
    string    Expected Result
  result.value.test_case_result_list.[N].steps.[N].actual_result
    string    Actual Results
  result.value.test_case_result_list.[N].steps.[N].result_name
    string    Test Result Name
  result.value.test_case_result_list.[N].number
    string    Case Result No.
  result.value.test_case_result_list.[N].author_name
    string    Creator Name
  result.value.test_case_result_list.[N].begin_time
    string    Execution Start Time
  result.value.test_case_result_list.[N].begin_time_timestamp
    integer    Execution Start Timestamp
  result.value.test_case_result_list.[N].end_time
    string    Execution End Time
  result.value.test_case_result_list.[N].end_time_timestamp
    integer    Execution End Timestamp
  result.value.test_case_result_list.[N].creation_date
    string    Creation time
  result.value.test_case_result_list.[N].creation_date_timestamp
    integer    Create Timestamp
  result.value.test_case_result_list.[N].last_modified
    string    Last Modification Time
  result.value.test_case_result_list.[N].last_modified_timestamp
    integer    Last Modification Time
  result.value.test_case_result_list.[N].last_change_time
    string    Last Change Time
  result.value.test_case_result_list.[N].last_change_time_timestamp
    integer    Last Change Time
  result.value.test_case_result_list.[N].dfx_test_result
    string    DFX test result
  result.value.test_case_result_list.[N].failure_cause
    string    Failure Cause
  result.value.test_case_result_list.[N].parent_uri
    string    Parent node URI (branch use case URI or iteration use case URI)
  result.value.test_case_result_list.[N].test_case_uri
    string    Branch Use Case URI
  result.value.test_case_result_list.[N].test_case_name
    string    Case Name
  result.value.test_case_result_list.[N].task_uri
    string    Test Task URI
  result.value.test_case_result_list.[N].result_name
    string    Test Result
  result.value.test_case_result_list.[N].test_result_ae
    string    Automatic execution
  result.value.test_case_result_list.[N].executor_id
    string    Executor ID
  result.value.test_case_result_list.[N].executor_name
    string    Executor Name
  result.value.test_case_result_list.[N].task_id
    string    Executor Task ID
  result.value.test_case_result_list.[N].execute_id
    string    Execution ID
  result.value.test_case_result_list.[N].time_cost
    integer    Execution Duration
  result.value.test_case_result_list.[N].step_txt
    string    Test Procedure
  result.value.test_case_result_list.[N].step_expect
    string    Test Procedure Expected Result
  result.value.test_case_result_list.[N].step_actual
    string    Actual result of the test procedure
  result.value.test_case_result_list.[N].step_result
    string    Test Procedure Result
  result.value.test_case_result_list.[N].release_dev
    string    Version No.
  result.value.test_case_result_list.[N].creation_version_uri
    string    Create Version URI
  result.value.test_case_result_list.[N].version_uri
    string    Version URI
  result.value.test_case_result_list.[N].project_id
    string    Project ID
  result.value.test_case_result_list.[N].report_url
    string    Execution result from the third-party system. The URL of the third-party system is returned.
  result.value.test_case_result_list.[N].test_case_number
    string    Test Case No.
  result.value.test_case_result_list.[N].service_type
    string    Test Type
  result.reason
    string    error message
  result.page_size
    integer    page size
  result.page_no
    integer    page number
  result.has_more
    boolean    has more
  error.code
    string    Error code of a service failure.
  error.reason
    string    Business failure message
  request_id
    string    request id
  server_address
    string    server address
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "error": {
    "code": "string",
    "reason": "string"
  },
  "request_id": "string",
  "result": {
    "has_more": true,
    "page_no": 0,
    "page_size": 0,
    "reason": "string",
    "total": 0,
    "value": {
      "flag": false,
      "task_result_vo": {
        "create_time": "2021-01-01T00:00:00Z",
        "create_time_timestamp": 1660617231016,
        "creator": "b088303066476b9eaefdb44aa23bca",
        "creator_name": "b088303066476b9eaefdb44aa23bca",
        "description": "description",
        "end_time": "2021-01-01T00:00:00Z",
        "end_time_timestamp": 1660617231016,
        "finish_flg": 1,
        "name": "task name",
        "owner": "owner",
        "owner_name": "owner name",
        "project_uuid": "klasier2dfj3qaw4jedfts",
        "release_dev": "Release Version Number",
        "result_code": 1,
        "result_name": "success",
        "start_time": "2021-01-01T00:00:00Z",
        "start_time_timestamp": 1660617231016,
        "task_uri": "001s16gt6q5",
        "update_time": "b088303066476b9eaefdb44aa23bca",
        "update_time_timestamp": 1660617231016,
        "updator": "Updated by",
        "updator_name": "b088303066476b9eaefdb44aa23bca",
        "uri": "001s91rs7kr",
        "version_uri": "b9eaw1es2fdb12"
      },
      "test_case_result_list": [
        {
          "author": "b088303066476b9eaefdb44aa23bca",
          "author_name": "Name",
          "begin_time": "string",
          "begin_time_timestamp": 1660617231016,
          "creation_date": "2021-01-01 00:00:00",
          "creation_date_timestamp": 1660617231016,
          "creation_version_uri": "8r89rwq4q",
          "description": "Description",
          "dfx_test_result": "DFX test result",
          "end_time": "string",
          "end_time_timestamp": 1660617231016,
          "execute_id": "Name",
          "executor_id": "b088303066476b9eaefdb44aa23bca",
          "executor_name": "Name",
          "failure_cause": "Failure Cause",
          "last_change_time": "string",
          "last_change_time_timestamp": 1660617231016,
          "last_modified": "string",
          "last_modified_timestamp": 1660617231016,
          "name": "master Result2020-10-09",
          "number": "NumberTestCase001",
          "parent_uri": "002s8g637u51",
          "preparation": "Prerequisites",
          "project_id": "f548dd75dcd54c2ea91baaea9d37e6a0",
          "rank": 1,
          "region": "cn-north-7",
          "release_dev": "1.0.1",
          "report_url": "Third-party URL",
          "result": 3,
          "result_name": "Success.",
          "round": 3,
          "service_type": "0",
          "step_actual": "Actual result of the test procedure",
          "step_expect": "Test Procedure Expected Result",
          "step_result": "Test Procedure Result",
          "step_txt": "Test Procedure",
          "steps": [
            {
              "actual_result": "\u003cp\u003eActual Results\u003c/p\u003e",
              "expect_result": "\u003cp\u003eExpected result:\u003c/p\u003e",
              "result": "1",
              "result_name": "Success",
              "test_step": "\u003cp\u003eProcedure description:\u003c/p\u003e"
            }
          ],
          "task_id": "Name",
          "task_uri": "002s8g637u51",
          "test_case_name": "002s8g637u51",
          "test_case_number": "Test Case No.",
          "test_case_uri": "002s8g637u51",
          "test_result_ae": "1",
          "time_cost": 100,
          "uri": "001s91rs7kr",
          "version_uri": "8r89rwq4q"
        }
      ],
      "update_case_uri_list": [
        "string"
      ],
      "uri": "001s16gt6q5"
    }
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
