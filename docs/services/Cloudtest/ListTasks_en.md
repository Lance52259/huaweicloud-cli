# ListTasks

Querying the Test Task List

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/{{project_id}}/versions/{{version_id}}/tasks/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    Version URI
  --creator_ids.[N]
    optional    array<string>    body    Creator ID Set
  --executor_ids.[N]
    optional    array<string>    body    Performer ID set
  --expiration_status_list.[N]
    optional    array<integer>    body    Filters expired test suites by status. The options are as follows, null, 0 (not expired), 1 (to be expired), 2 (expired), 3 (extended), and 4 (completed as scheduled).
  --is_polling_query
    optional    boolean    body    Whether to perform polling query
  --is_query_associated_case_list
    optional    boolean    body    Obtain Associated Case List
  --keyword
    optional    string    body    Keyword query, task name or ID
  --own
    optional    boolean    body    Is it mine
  --owner_ids.[N]
    optional    array<string>    body    Owner ID set.
  --page_no
    optional    integer    body    Current Page
  --page_size
    optional    integer    body    Number of records on each page
  --plan_end_end_timestamp
    optional    integer    body    Schedule End Time Filter End Timestamp
  --plan_end_start_timestamp
    optional    integer    body    Planned End Time Filter Start Timestamp
  --plan_start_end_timestamp
    optional    integer    body    Planned Start Time Filter End Timestamp
  --plan_start_start_timestamp
    optional    integer    body    Plan Start Time Filter Start Timestamp
  --release_dev_list.[N]
    optional    array<string>    body    Release Version Number Set
  --result_codes.[N]
    optional    array<string>    body    Result code set.
  --service_type
    optional    integer    body    Type of service
  --sort_field
    optional    string    body    Sort Field
  --sort_type
    optional    string    body    Sort By
  --status_codes.[N]
    optional    array<string>    body    Status code set.
  --tags.[N]
    optional    array<string>    body    Label Set
  --uris.[N]
    optional    array<string>    body    Test task URI set.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTasks --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTasks --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "creator_ids": [
      {}
    ],
    "executor_ids": [
      {}
    ],
    "expiration_status_list": [
      {}
    ],
    "is_polling_query": false,
    "is_query_associated_case_list": false,
    "keyword": "Task Name",
    "own": true,
    "owner_ids": [
      {}
    ],
    "page_no": 1,
    "page_size": 10,
    "plan_end_end_timestamp": 1660617261028,
    "plan_end_start_timestamp": 1660617261026,
    "plan_start_end_timestamp": 1660617231018,
    "plan_start_start_timestamp": 1660617231016,
    "release_dev_list": [
      {}
    ],
    "result_codes": [
      {}
    ],
    "service_type": 0,
    "sort_field": "number",
    "sort_type": "ASC",
    "status_codes": [
      {}
    ],
    "tags": [
      {}
    ],
    "uris": [
      {}
    ]
  },
  "path": {
    "project_id": "value",
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTasks --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the total number of records, the value is 0. This parameter is valid only for pagination requests
  result.value.tasks.[N].uri
    string    Test task URI
  result.value.tasks.[N].name
    string    Test Task Name
  result.value.tasks.[N].stage
    string    Test Phase
  result.value.tasks.[N].number
    string    Numbering
  result.value.tasks.[N].tags
    string    Labels
  result.value.tasks.[N].description
    string    Descriptions
  result.value.tasks.[N].region
    string    area of
  result.value.tasks.[N].author_id
    string    Creator ID
  result.value.tasks.[N].author_name
    string    Creator Name
  result.value.tasks.[N].owner_id
    string    Owner ID
  result.value.tasks.[N].owner_name
    string    Owner Name
  result.value.tasks.[N].parent_uri
    string    Parent Task URI
  result.value.tasks.[N].parent_path
    string    Parent Task Path
  result.value.tasks.[N].origin_uri
    string    Source task URI
  result.value.tasks.[N].version_uri
    string    Version URI
  result.value.tasks.[N].branch_uri
    string    Branch URI
  result.value.tasks.[N].version_name
    string    Version Name
  result.value.tasks.[N].creation_date
    string    Creation Time
  result.value.tasks.[N].create_date_timestamp
    integer    Creation Time Timestamp
  result.value.tasks.[N].update_time
    string    Update Time
  result.value.tasks.[N].update_time_timestamp
    integer    Update Time Timestamp
  result.value.tasks.[N].relation_change_time
    string    Time when the association relationship is modified.
  result.value.tasks.[N].relation_change_time_timestamp
    integer    Association Modification Time Timestamp
  result.value.tasks.[N].test_case_condition
    string    Dynamic Task Case Filter Criteria
  result.value.tasks.[N].updator_id
    string    Modifier ID
  result.value.tasks.[N].updator_name
    string    Modifier Name
  result.value.tasks.[N].relation_changer_id
    string    Association Modifier ID
  result.value.tasks.[N].service_type
    integer    Service Type ID
  result.value.tasks.[N].service_type_name
    string    Service Type Name
  result.value.tasks.[N].tag_list.[N]
    array<string>    Tag Name Set
  result.value.tasks.[N].module_id
    string    Module ID
  result.value.tasks.[N].module_name
    string    Module Name
  result.value.tasks.[N].module_path
    string    Module path
  result.value.tasks.[N].module_path_name
    string    Module Path Name
  result.value.tasks.[N].release_dev
    string    Release Version Number
  result.value.tasks.[N].ext_param
    string    Extended parameters
  result.value.tasks.[N].execute_way
    integer    Execution mode (1, serial; 2, parallel)
  result.value.tasks.[N].execute_type
    integer    Execution type (0, smoke; 1, scheduled)
  result.value.tasks.[N].status_code
    integer    Life cycle status code
  result.value.tasks.[N].status_name
    string    Lifecycle State Name
  result.value.tasks.[N].result_code
    integer    Execution result code
  result.value.tasks.[N].result_name
    string    Execution Status Name
  result.value.tasks.[N].execute_status_code
    integer    Echo Execution Status Code
  result.value.tasks.[N].execute_status_name
    string    Echo Execution Status Name
  result.value.tasks.[N].executor_id
    string    Executor ID
  result.value.tasks.[N].executor_name
    string    Executor Name
  result.value.tasks.[N].execute_latest_time
    string    Latest Execution Time
  result.value.tasks.[N].execute_latest_time_timestamp
    integer    Timestamp of the latest execution time.
  result.value.tasks.[N].execute_duration
    string    Execution Duration
  result.value.tasks.[N].execute_times
    integer    Execution Times
  result.value.tasks.[N].project_uuid
    string    Project ID
  result.value.tasks.[N].case_operation_info.test_cases_info.[N].sort
    integer    Sort Order
  result.value.tasks.[N].case_operation_info.test_cases_info.[N].case_uri
    string    Case uri
  result.value.tasks.[N].case_operation_info.test_cases_info.[N].is_available
    integer    Available or not
  result.value.tasks.[N].case_operation_info.test_cases_info.[N].test_case_name
    string    Case Name
  result.value.tasks.[N].case_operation_info.test_cases_info.[N].test_case_number
    string    Case No.
  result.value.tasks.[N].case_operation_info.set_up_cases_info.[N].sort
    integer    Sort Order
  result.value.tasks.[N].case_operation_info.set_up_cases_info.[N].case_uri
    string    Case uri
  result.value.tasks.[N].case_operation_info.set_up_cases_info.[N].is_available
    integer    Available or not
  result.value.tasks.[N].case_operation_info.set_up_cases_info.[N].test_case_name
    string    Case Name
  result.value.tasks.[N].case_operation_info.set_up_cases_info.[N].test_case_number
    string    Case No.
  result.value.tasks.[N].case_operation_info.tear_down_cases_info.[N].sort
    integer    Sort Order
  result.value.tasks.[N].case_operation_info.tear_down_cases_info.[N].case_uri
    string    Case uri
  result.value.tasks.[N].case_operation_info.tear_down_cases_info.[N].is_available
    integer    Available or not
  result.value.tasks.[N].case_operation_info.tear_down_cases_info.[N].test_case_name
    string    Case Name
  result.value.tasks.[N].case_operation_info.tear_down_cases_info.[N].test_case_number
    string    Case No.
  result.value.tasks.[N].assign_case_num
    integer    Number of Associated Cases
  result.value.tasks.[N].finish_case_num
    integer    Number of Completed Cases
  result.value.tasks.[N].assign_defect_num
    integer    Number of Associated Defects
  result.value.tasks.[N].task_assign_msg
    string    Task-associated case change message
  result.value.tasks.[N].iterator_version_uri
    string    URI of the iteration to which the test suite belongs. If the test suite is not created in an iteration, null is returned.
  result.value.tasks.[N].result_number_list.[N].name
    string    Name
  result.value.tasks.[N].result_number_list.[N].value
    integer    Values
  result.value.tasks.[N].result_number_list.[N].code
    string    coded
  result.value.tasks.[N].finish_date
    string    Test Suite Completion Time
  result.value.tasks.[N].finish_date_timestamp
    integer    Test Suite Completion Timestamp
  result.value.tasks.[N].plan_start_date
    string    Planned Start Time
  result.value.tasks.[N].plan_start_timestamp
    integer    Schedule Start Timestamp
  result.value.tasks.[N].plan_end_date
    string    Planned End Time
  result.value.tasks.[N].plan_end_timestamp
    integer    Schedule End Timestamp
  result.value.tasks.[N].expiration_status
    integer    Indicates the test suite status. The value can be null (no status), 0 (not expired), 1 (to be expired), 2 (expired), 3 (extended), or 4 (completed as scheduled).
  result.value.tasks.[N].expiration_status_name
    string    Indicates the name of the expired status of a test suite. The value can be No status (status not displayed), Unexpired, About to expire, Expired, Delayed completion, or Completed as scheduled. (on schedule completion)
  result.value.running_count
    integer    Number of Tasks Being Executed
  result.reason
    string    Business failure message. This parameter is valid only for internal interfaces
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
    string    This attribute is available only for internal interfaces.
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
      "running_count": 1,
      "tasks": [
        {
          "assign_case_num": 2,
          "assign_defect_num": 2,
          "author_id": "b088303066476b9eaefdb44aa23bca",
          "author_name": "Creator Name",
          "branch_uri": "b9eaw1es2fdb12",
          "case_operation_info": {
            "set_up_cases_info": [
              {
                "case_uri": "89kjdkfikddkuvy",
                "is_available": 1,
                "sort": 1,
                "test_case_name": "Name 01",
                "test_case_number": "NO.01"
              }
            ],
            "tear_down_cases_info": [
              {
                "case_uri": "89kjdkfikddkuvy",
                "is_available": 1,
                "sort": 1,
                "test_case_name": "Name 01",
                "test_case_number": "NO.01"
              }
            ],
            "test_cases_info": [
              {
                "case_uri": "89kjdkfikddkuvy",
                "is_available": 1,
                "sort": 1,
                "test_case_name": "Name 01",
                "test_case_number": "NO.01"
              }
            ]
          },
          "create_date_timestamp": 1660617231016,
          "creation_date": "string",
          "description": "Descriptions",
          "execute_duration": "00:00:42",
          "execute_latest_time": "string",
          "execute_latest_time_timestamp": 1660617231016,
          "execute_status_code": 1,
          "execute_status_name": "In operation",
          "execute_times": 1,
          "execute_type": 1,
          "execute_way": 1,
          "executor_id": "11hj3qaw4jnkdsfts",
          "executor_name": "Executor Name",
          "expiration_status": 0,
          "expiration_status_name": "Unexpired",
          "ext_param": "Extended parameters",
          "finish_case_num": 2,
          "finish_date": "string",
          "finish_date_timestamp": 1660617231016,
          "iterator_version_uri": "001ta94t35a",
          "module_id": "hyuiugifdso",
          "module_name": "Module Name 01",
          "module_path": "id1/id2",
          "module_path_name": "Module 1/Module 2",
          "name": "Name 01",
          "number": "NO.01",
          "origin_uri": "d1j2f30cvpkq",
          "owner_id": "efdb403066474ab08836b9eaa23bca",
          "owner_name": "Owner Name",
          "parent_path": "/d2017a1b4fbd4a8e995611c2d6e0c301/01hs9bgkr98/",
          "parent_uri": "00rt40cvpkq",
          "plan_end_date": "string",
          "plan_end_timestamp": 1660617261016,
          "plan_start_date": "string",
          "plan_start_timestamp": 1660617231016,
          "project_uuid": "klasier2dfj3qaw4jedfts",
          "region": "cn-north-7",
          "relation_change_time": "string",
          "relation_change_time_timestamp": 1660617231016,
          "relation_changer_id": "b088303066476b9eaefdb44aa23bca",
          "release_dev": "Version No. 01",
          "result_code": 1,
          "result_name": "1",
          "result_number_list": [
            {
              "name": "Newly built",
              "value": 22
            }
          ],
          "service_type": 0,
          "service_type_name": "Function test",
          "stage": "alpha",
          "status_code": 1,
          "status_name": "1",
          "tag_list": [
            "Label 1"
          ],
          "tags": "e79798f0f4424f16b189558bad1206aa,6e3c9767092948f0bd15d4f1b479ee0c",
          "task_assign_msg": "Task created successfully. %s cases added successfully. %s cases do not exist and cannot be added.",
          "test_case_condition": "[{\"fieldName\":\"autoType\",\"fieldValue\":\"0\",\"operator\":\"=\"}]",
          "update_time": "string",
          "update_time_timestamp": 1660617231016,
          "updator_id": "b088303066476b9eaefdb44aa23bca",
          "updator_name": "Name 01",
          "uri": "001s16gt6q5",
          "version_name": "Branches",
          "version_uri": "b9eaw1es2fdb12"
        }
      ]
    }
  },
  "server_address": "string",
  "status": "string"
}
```
### Error response example (HTTP 400)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 401)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 404)

```json
{
  "code": "string",
  "reason": "string"
}
```
### Error response example (HTTP 500)

```json
{
  "code": "string",
  "reason": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
