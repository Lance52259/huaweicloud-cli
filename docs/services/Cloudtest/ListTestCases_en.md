# ListTestCases

List test cases

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /v4/{{project_uuid}}/testcases/batch-list`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    path    Project ID
  --case_uris.[N]
    optional    array<string>    body    Test Case URI Collection
  --feature_uri
    optional    string    body    Directory URI
  --keyword
    optional    string    body    Keyword query, test case name or number
  --module_ids.[N]
    optional    array<string>    body    Module ID Collection
  --name
    optional    string    body    Test Case Name
  --number
    optional    string    body    Test Case Number
  --owner_ids.[N]
    optional    array<string>    body    Handler ID Collection
  --page_no
    optional    integer    body    Current Page Number
  --page_size
    optional    integer    body    Number of Items Per Page
  --rank_ids.[N]
    optional    array<string>    body    Test Case Level ID Collection
  --service_type
    optional    integer    body    Service Type
  --sort_field
    optional    string    body    Sort Field
  --sort_type
    optional    string    body    Sort Type
  --stage_type
    optional    integer    body    Stage Process: 2-Test Design, 3-Test Execution, 4-Quality Report
  --status_codes.[N]
    optional    array<string>    body    Status Code Collection
  --version_uri
    optional    string    body    Version URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTestCases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTestCases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "case_uris": [
      {}
    ],
    "feature_uri": "004s6kfel2q",
    "keyword": "TestCaseName",
    "module_ids": [
      {}
    ],
    "name": "TestCaseName",
    "number": "TestCaseNumber",
    "owner_ids": [
      {}
    ],
    "page_no": 1,
    "page_size": 10,
    "rank_ids": [
      {}
    ],
    "service_type": 3,
    "sort_field": "testCaseNumber",
    "sort_type": "ASC",
    "stage_type": 2,
    "status_codes": [
      {}
    ],
    "version_uri": "005t8asecn21"
  },
  "path": {
    "project_uuid": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTestCases --cli-profile=profileName --cli-jsonInput=request.json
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

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
