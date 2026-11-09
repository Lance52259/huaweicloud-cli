# ListAllTestCases

Querying the Case List

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/{{project_id}}/testcases/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --associate_issue_detail
    optional    boolean    body    Return Requirement Details (Requirement Name and Requirement ID)
  --associated_defects
    optional    boolean    body    Is it associated with demand? (null, not limited; false, not associated; true, associated)
  --associated_issue
    optional    boolean    body    Is it associated with demand? (null, not limited; false, not associated; true, associated)
  --case_type
    optional    integer    body    Case Type
  --case_uris.[N]
    optional    array<string>    body    Test case URI set
  --create_end_time
    optional    string    body    Creation End Time
  --create_start_time
    optional    string    body    Creation Start Time
  --creator_ids.[N]
    optional    array<string>    body    Creator ID Set
  --custom_field_info.[N].field_name
    optional    string    body    User-defined field name. The ID is obtained first and then the fieldName is obtained.
  --custom_field_info.[N].id
    optional    integer    body    Test Case Custom Field Id
  --custom_field_info.[N].values.[N]
    optional    array<string>    body    Test Case Custom Field Value
  --execute_end_time
    optional    string    body    Execution End Time
  --execute_start_time
    optional    string    body    Execution Start Time
  --executor_ids.[N]
    optional    array<string>    body    Performer ID Set
  --exeplatforms.[N]
    optional    array<string>    body    Execution Platform
  --feature_uri
    optional    string    body    Directory URI
  --include_sub_feature
    optional    boolean    body    Indicates whether to query subdirectories. The default value is true.
  --include_sub_issue
    optional    boolean    body    Whether to query cases associated with sub-requirements. The default value is true.
  --is_keyword
    optional    boolean    body    Whether to combine keywords
  --issue_id
    optional    string    body    Requirement No.
  --issue_tree_search
    optional    boolean    body    Whether to query associated cases by clicking the requirement tree
  --iteration_ids.[N]
    optional    array<string>    body    Home iteration ID set.
  --keyword
    optional    string    body    Keyword query, case name or ID
  --label_ids.[N]
    optional    array<string>    body    Tag ID set.
  --module_ids.[N]
    optional    array<string>    body    Module ID set.
  --not_assign_task
    optional    boolean    body    If this field is set to false, all test cases are queried. If this field is set to true, test cases that are not assigned with test suites are queried.
  --own
    optional    boolean    body    Is it mine
  --owner_ids.[N]
    optional    array<string>    body    Processor ID Set
  --page_no
    optional    integer    body    Current Page
  --page_size
    optional    integer    body    Number of records on each page
  --rank_ids.[N]
    optional    array<string>    body    Case Level ID Set
  --result_codes.[N]
    optional    array<string>    body    Result code set.
  --review_status
    optional    integer    body    Case Review Status
  --service_type
    optional    integer    body    Type of service
  --service_types.[N]
    optional    array<integer>    body    Service Type Set
  --sort_field
    optional    string    body    Sorting Field
  --sort_type
    optional    string    body    Sort By
  --stage_type
    optional    integer    body    Phased process (2, test design, 3, test execution, 4, quality report)
  --status_codes.[N]
    optional    array<string>    body    Status code set.
  --task_uri
    optional    string    body    Test suite URI
  --test_designs.[N]
    optional    array<boolean>    body    Is it from the test design? (null or [true, false], no limit, [true], from test design, [false], not from test design)
  --test_types.[N]
    optional    array<string>    body    type of
  --useOffset
    optional    boolean    body    -
  --version_uri
    optional    string    body    Version URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListAllTestCases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListAllTestCases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "associate_issue_detail": true,
    "associated_defects": true,
    "associated_issue": true,
    "case_type": 0,
    "case_uris": [
      {}
    ],
    "create_end_time": "2021-11-04 23:59:59",
    "create_start_time": "2021-11-04 00:00:00",
    "creator_ids": [
      {}
    ],
    "custom_field_info": [
      {
        "field_name": "custom_field_10",
        "id": 1,
        "values": [
          {}
        ]
      }
    ],
    "execute_end_time": "2021-11-04 23:59:59",
    "execute_start_time": "2021-11-04 00:00:00",
    "executor_ids": [
      {}
    ],
    "exeplatforms": [
      {}
    ],
    "feature_uri": "004s6kfel2q",
    "include_sub_feature": false,
    "include_sub_issue": false,
    "is_keyword": false,
    "issue_id": "3917852",
    "issue_tree_search": false,
    "iteration_ids": [
      {}
    ],
    "keyword": "Case Name",
    "label_ids": [
      {}
    ],
    "module_ids": [
      {}
    ],
    "not_assign_task": true,
    "own": true,
    "owner_ids": [
      {}
    ],
    "page_no": 1,
    "page_size": 10,
    "rank_ids": [
      {}
    ],
    "result_codes": [
      {}
    ],
    "review_status": 0,
    "service_type": 3,
    "service_types": [
      {}
    ],
    "sort_field": "testCaseNumber",
    "sort_type": "ASC",
    "stage_type": 2,
    "status_codes": [
      {}
    ],
    "task_uri": "taskUri",
    "test_designs": [
      {}
    ],
    "test_types": [
      {}
    ],
    "useOffset": true,
    "version_uri": "005t8asecn21"
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListAllTestCases --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the total number of records, the value is 0. This parameter is valid only for pagination requests.
  result.value.[N].uri
    string    Case URI
  result.value.[N].name
    string    Case Name
  result.value.[N].owner.id
    string    ID
  result.value.[N].owner.name
    string    Name
  result.value.[N].status.id
    string    ID
  result.value.[N].status.name
    string    Name
  result.value.[N].result.id
    string    ID
  result.value.[N].result.name
    string    Name
  result.value.[N].module.id
    string    ID
  result.value.[N].module.name
    string    Name
  result.value.[N].iteration.id
    string    ID
  result.value.[N].iteration.name
    string    Name
  result.value.[N].exeplatform
    string    Execution platform, for example, apittest and other third-party execution platforms
  result.value.[N].number
    string    Case No.
  result.value.[N].description
    string    Case Description
  result.value.[N].rank_id
    string    Case Level
  result.value.[N].feature_uri
    string    Directory URI
  result.value.[N].release_dev
    string    Version No.
  result.value.[N].is_keyword
    boolean    Whether to combine keywords
  result.value.[N].script_url
    string    Script Path
  result.value.[N].report_url
    string    Real-Time Reporting Address
  result.value.[N].project_uuid
    string    Project ID
  result.value.[N].service_type.id
    string    ID
  result.value.[N].service_type.name
    string    Name
  result.value.[N].test_type.id
    integer    database storing numbers
  result.value.[N].test_type.name
    string    Value displayed on the page
  result.value.[N].create_info.time
    string    Creation Time
  result.value.[N].create_info.timestamp
    integer    Create Timestamp
  result.value.[N].create_info.user_id
    string    User ID
  result.value.[N].create_info.user_name
    string    User Name
  result.value.[N].execute_info.time
    string    Execution Start Time
  result.value.[N].execute_info.timestamp
    integer    Execution Start Timestamp
  result.value.[N].execute_info.duration
    string    Execution Duration
  result.value.[N].execute_info.user_id
    string    User ID
  result.value.[N].execute_info.user_name
    string    User Name
  result.value.[N].execute_info.execute_times
    integer    Execution Times
  result.value.[N].associate_issue_info.associate
    boolean    Associated or Not
  result.value.[N].associate_issue_info.issue_id
    string    Requirement ID
  result.value.[N].associate_issue_info.tracker_id
    string    Requirement Type
  result.value.[N].associate_issue_info.board_id
    string    Work Item Level ID
  result.value.[N].associate_issue_info.tracker_name
    string    Requirement Type Name
  result.value.[N].associate_defect_info.associate
    boolean    Associated or Not
  result.value.[N].associate_defect_info.associate_count
    integer    Number of Associated Defects
  result.value.[N].case_type
    integer    Case Type
  result.value.[N].labels.[N].uri
    string    uri
  result.value.[N].labels.[N].region
    string    region id
  result.value.[N].labels.[N].label_name
    string    label name
  result.value.[N].labels.[N].service_type
    string    Service type
  result.value.[N].labels.[N].resource_type
    string    Resource type (TestCase, case; Task, test suite)
  result.value.[N].labels.[N].project_id
    string    Project ID
  result.value.[N].custom_field_info.[N].type
    string    Field Type (Single-line text, multi-line text, radio box, check box, date, number, and user)
  result.value.[N].custom_field_info.[N].value
    string    Test Case Custom Field Value
  result.value.[N].custom_field_info.[N].custom_field_param
    string    Name of the input or output parameter of a customized field in a project case.
  result.value.[N].custom_field_info.[N].user_name
    string    User name corresponding to the customized field of the user type test case. Fields of other types are not returned.
  result.value.[N].is_test_design
    boolean    Is it from the test design? (null, not limited; false, not from test design; true, from test design)
  result.value.[N].last_modified
    integer    Last modification time (null, unlimited)
  result.value.[N].review_status
    integer    Case Review Status (null, 0 to 127)
  result.reason
    string    Business failure message. This parameter is valid only for internal interfaces.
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
    "value": [
      {
        "associate_defect_info": {
          "associate": true,
          "associate_count": 1
        },
        "associate_issue_info": {
          "associate": true,
          "board_id": "443ef10e6c954b00a24ed6ce6864854a",
          "issue_id": "4654022505049243648",
          "tracker_id": "1",
          "tracker_name": "IR"
        },
        "case_type": 0,
        "create_info": {
          "time": "2021-11-06 00:00:01",
          "timestamp": 1660617231016,
          "user_id": "efdb403066474ab08836b9eeaaa23bca",
          "user_name": "Tester"
        },
        "custom_field_info": [
          {
            "custom_field_param": "custom_field_1",
            "type": "text",
            "user_name": "TesterA",
            "value": "aaa111"
          }
        ],
        "description": "Case Description",
        "execute_info": {
          "duration": "00:00:10",
          "execute_times": 1,
          "time": "2021-11-06 12:00:00",
          "timestamp": 1660617231016,
          "user_id": "efdb403066474ab08836b9eeaaa23bca",
          "user_name": "Tester"
        },
        "exeplatform": "apittest",
        "feature_uri": "001rv8u6cts1",
        "is_keyword": false,
        "is_test_design": true,
        "iteration": {
          "id": "id",
          "name": "name"
        },
        "labels": [
          {
            "uri": "004sobn0n0t2"
          },
          {
            "uri": "004sobn0n0t3"
          }
        ],
        "last_modified": 1705580778,
        "module": {
          "id": "id",
          "name": "name"
        },
        "name": "Test Cases",
        "number": "10010",
        "owner": {
          "id": "id",
          "name": "name"
        },
        "project_uuid": "bcfb102f3bef45ab87f0f9ea6fc4f49c",
        "rank_id": "2",
        "release_dev": "1.0.1",
        "report_url": "string",
        "result": {
          "id": "id",
          "name": "name"
        },
        "review_status": 1,
        "script_url": "/script/test.py",
        "service_type": {
          "id": "id",
          "name": "name"
        },
        "status": {
          "id": "id",
          "name": "name"
        },
        "test_type": {
          "id": 1,
          "name": "Displayed value"
        },
        "uri": "001rv8lk4he"
      }
    ]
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
