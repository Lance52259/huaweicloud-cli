# ShowTask

Show test suite details

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /v4/{{project_uuid}}/tasks/{{task_uri}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    Project ID
  --task_uri
    required    string    path    Test suite URI
  --version_uri
    optional    string    query    Branch/iterator URI
```

## Examples

```bash
hcloud Cloudtest ShowTask --cli-profile=profileName --project_uuid=value --task_uri=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    success|error
  result.total
    integer    When the starting record number is greater than the actual total number, the value is 0. Only available for paginated requests
  result.value.uri
    string    Test task URI
  result.value.name
    string    Test Task Name
  result.value.stage
    string    Test Phase
  result.value.number
    string    Numbering
  result.value.tags
    string    Labels
  result.value.description
    string    Descriptions
  result.value.region
    string    area of
  result.value.author_id
    string    Creator ID
  result.value.author_name
    string    Creator Name
  result.value.owner_id
    string    Owner ID
  result.value.owner_name
    string    Owner Name
  result.value.parent_uri
    string    Parent Task URI
  result.value.parent_path
    string    Parent Task Path
  result.value.origin_uri
    string    Source task URI
  result.value.version_uri
    string    Version URI
  result.value.branch_uri
    string    Branch URI
  result.value.version_name
    string    Version Name
  result.value.creation_date
    string    Creation Time
  result.value.create_date_timestamp
    integer    Creation Time Timestamp
  result.value.update_time
    string    Update Time
  result.value.update_time_timestamp
    integer    Update Time Timestamp
  result.value.relation_change_time
    string    Time when the association relationship is modified.
  result.value.relation_change_time_timestamp
    integer    Association Modification Time Timestamp
  result.value.test_case_condition
    string    Dynamic Task Case Filter Criteria
  result.value.updator_id
    string    Modifier ID
  result.value.updator_name
    string    Modifier Name
  result.value.relation_changer_id
    string    Association Modifier ID
  result.value.service_type
    integer    Service Type ID
  result.value.service_type_name
    string    Service Type Name
  result.value.tag_list.[N]
    array<string>    Tag Name Set
  result.value.module_id
    string    Module ID
  result.value.module_name
    string    Module Name
  result.value.module_path
    string    Module path
  result.value.module_path_name
    string    Module Path Name
  result.value.release_dev
    string    Release Version Number
  result.value.ext_param
    string    Extended parameters
  result.value.execute_way
    integer    Execution mode (1, serial; 2, parallel)
  result.value.execute_type
    integer    Execution type (0, smoke; 1, scheduled)
  result.value.status_code
    integer    Life cycle status code
  result.value.status_name
    string    Lifecycle State Name
  result.value.result_code
    integer    Execution result code
  result.value.result_name
    string    Execution Status Name
  result.value.execute_status_code
    integer    Echo Execution Status Code
  result.value.execute_status_name
    string    Echo Execution Status Name
  result.value.executor_id
    string    Executor ID
  result.value.executor_name
    string    Executor Name
  result.value.execute_latest_time
    string    Latest Execution Time
  result.value.execute_latest_time_timestamp
    integer    Timestamp of the latest execution time.
  result.value.execute_duration
    string    Execution Duration
  result.value.execute_times
    integer    Execution Times
  result.value.project_uuid
    string    Project ID
  result.value.case_operation_info.test_cases_info.[N].sort
    integer    Sort Order
  result.value.case_operation_info.test_cases_info.[N].case_uri
    string    Case uri
  result.value.case_operation_info.test_cases_info.[N].is_available
    integer    Available or not
  result.value.case_operation_info.test_cases_info.[N].test_case_name
    string    Case Name
  result.value.case_operation_info.test_cases_info.[N].test_case_number
    string    Case No.
  result.value.case_operation_info.set_up_cases_info.[N].sort
    integer    Sort Order
  result.value.case_operation_info.set_up_cases_info.[N].case_uri
    string    Case uri
  result.value.case_operation_info.set_up_cases_info.[N].is_available
    integer    Available or not
  result.value.case_operation_info.set_up_cases_info.[N].test_case_name
    string    Case Name
  result.value.case_operation_info.set_up_cases_info.[N].test_case_number
    string    Case No.
  result.value.case_operation_info.tear_down_cases_info.[N].sort
    integer    Sort Order
  result.value.case_operation_info.tear_down_cases_info.[N].case_uri
    string    Case uri
  result.value.case_operation_info.tear_down_cases_info.[N].is_available
    integer    Available or not
  result.value.case_operation_info.tear_down_cases_info.[N].test_case_name
    string    Case Name
  result.value.case_operation_info.tear_down_cases_info.[N].test_case_number
    string    Case No.
  result.value.assign_case_num
    integer    Number of Associated Cases
  result.value.finish_case_num
    integer    Number of Completed Cases
  result.value.assign_defect_num
    integer    Number of Associated Defects
  result.value.task_assign_msg
    string    Task-associated case change message
  result.value.iterator_version_uri
    string    URI of the iteration to which the test suite belongs. If the test suite is not created in an iteration, null is returned.
  result.value.result_number_list.[N].name
    string    Name
  result.value.result_number_list.[N].value
    integer    Values
  result.value.result_number_list.[N].code
    string    coded
  result.value.finish_date
    string    Test Suite Completion Time
  result.value.finish_date_timestamp
    integer    Test Suite Completion Timestamp
  result.value.plan_start_date
    string    Planned Start Time
  result.value.plan_start_timestamp
    integer    Schedule Start Timestamp
  result.value.plan_end_date
    string    Planned End Time
  result.value.plan_end_timestamp
    integer    Schedule End Timestamp
  result.value.expiration_status
    integer    Indicates the test suite status. The value can be null (no status), 0 (not expired), 1 (to be expired), 2 (expired), 3 (extended), or 4 (completed as scheduled).
  result.value.expiration_status_name
    string    Indicates the name of the expired status of a test suite. The value can be No status (status not displayed), Unexpired, About to expire, Expired, Delayed completion, or Completed as scheduled. (on schedule completion)
  result.reason
    string    Prompt content for business failure, only available for internal interfaces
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
    string    Passed by the interface caller. It is recommended to use UUID to ensure the uniqueness of the request.
  server_address
    string    Only available for internal interfaces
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
  },
  "server_address": "string",
  "status": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
