# ListTestCasesByIssue

Querying the Case List of a Requirement

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /testrelation/v4/{{project_id}}/issues/{{issue_id}}/testcases/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    string    path    Requirement ID.
  --key_word
    optional    string    body    keywords
  --page_no
    optional    integer    body    Page No.
  --page_size
    optional    integer    body    Number of pages
  --rank_ids.[N]
    optional    array<string>    body    Case Level ID Set
  --relate_type
    optional    string    body    Association Type
  --result_codes.[N]
    optional    array<string>    body    Result code set
  --sort_field
    optional    string    body    Sorting Field
  --sort_type
    optional    string    body    Sort Type
  --version_uri
    optional    string    body    Version URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListTestCasesByIssue --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListTestCasesByIssue --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "key_word": "keyWord",
    "page_no": 1,
    "page_size": 10,
    "rank_ids": [
      {}
    ],
    "relate_type": "bug/requirement",
    "result_codes": [
      {}
    ],
    "sort_field": "name",
    "sort_type": "DESC",
    "version_uri": "858ds8ew2"
  },
  "path": {
    "issue_id": "value",
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListTestCasesByIssue --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.case_status_map.{*}
    integer    Case Status
  result.value.new_create
    integer    New state
  result.value.designing
    integer    Design state
  result.value.finished
    integer    Completion status
  result.value.testing
    integer    Testing state
  result.value.test_case_num
    integer    Number of cases associated with the requirement
  result.value.testcases.[N].uri
    string    Resource URI
  result.value.testcases.[N].type
    string    Resource type
  result.value.testcases.[N].author
    string    Created By
  result.value.testcases.[N].name
    string    Name
  result.value.testcases.[N].rank
    integer    Levels
  result.value.testcases.[N].preparation
    string    Preconditions
  result.value.testcases.[N].remark
    string    Remarks
  result.value.testcases.[N].stage
    string    Test Phase
  result.value.testcases.[N].activity
    string    Type of test
  result.value.testcases.[N].keywords
    string    Key words
  result.value.testcases.[N].market
    string    apitest Mark whether the code has been committed
  result.value.testcases.[N].designer
    string    Designers
  result.value.testcases.[N].tags
    string    Labels
  result.value.testcases.[N].execute_parameter
    string    Execution Parameters
  result.value.testcases.[N].region
    string    Logical region
  result.value.testcases.[N].owner
    string    Handler ID, which is specified by the IteratorTestCase field.
  result.value.testcases.[N].last_modifier
    string    Last Modified By
  result.value.testcases.[N].last_modified
    string    Last modification time.
  result.value.testcases.[N].last_modified_timestamp
    integer    Modification Time Timestamp
  result.value.testcases.[N].last_change_time
    string    Last Change Time
  result.value.testcases.[N].version_uri
    string    Version URI
  result.value.testcases.[N].origin_uri
    string    Source Resource URI
  result.value.testcases.[N].parent_uri
    string    Parent Resource URI
  result.value.testcases.[N].parent_path
    string    Parent Resource Path
  result.value.testcases.[N].creation_version_uri
    string    Create Version URI
  result.value.testcases.[N].creation_date
    string    Creation Time
  result.value.testcases.[N].creation_date_timestamp
    integer    Creation Time Timestamp
  result.value.testcases.[N].author_name
    string    Creator Name
  result.value.testcases.[N].comment
    string    Remarks
  result.value.testcases.[N].number
    string    Numbering
  result.value.testcases.[N].case_type
    integer    Case Type
  result.value.testcases.[N].platform_type
    integer    Execution Platform Type
  result.value.testcases.[N].service_type
    integer    Type of service
  result.value.testcases.[N].service_type_name
    string    Service Type Name
  result.value.testcases.[N].test_type
    integer    Type of test
  result.value.testcases.[N].test_type_name
    string    Test Type Name
  result.value.testcases.[N].design_note
    string    DESIGN DESCRIPTION
  result.value.testcases.[N].test_step
    string    Test Procedure
  result.value.testcases.[N].expect_output
    string    Desired outcome
  result.value.testcases.[N].env_type
    string    Test Environment Type
  result.value.testcases.[N].exe_platform
    string    Execution Platform
  result.value.testcases.[N].testcase_project
    string    Test Engineering
  result.value.testcases.[N].svn_script_path
    string    Script Path
  result.value.testcases.[N].map_restrict
    string    Constraints
  result.value.testcases.[N].network_script_name
    string    Network Script Name
  result.value.testcases.[N].auto_type
    integer    Automation type. 0, non-automation 1, automation
  result.value.testcases.[N].to_be_auto_exec
    integer    be executed automatically
  result.value.testcases.[N].last_result
    string    Last Result
  result.value.testcases.[N].last_result_uri
    string    Last Result Uri
  result.value.testcases.[N].feature_uri
    string    Directory Uri
  result.value.testcases.[N].feature_name
    string    Directory name
  result.value.testcases.[N].interface_name
    string    Test Interface Name
  result.value.testcases.[N].snp_no
    string    Network problem ID
  result.value.testcases.[N].dr_relation_id
    string    Associated Requirement No.
  result.value.testcases.[N].issue_name
    string    Requirement Name
  result.value.testcases.[N].test_base_num
    string    Test Base
  result.value.testcases.[N].automatically_executed
    integer    Whether the task is automatically executed
  result.value.testcases.[N].first_execute_time
    string    First Execution Time
  result.value.testcases.[N].detect_type
    string    Detection Type
  result.value.testcases.[N].execute_param
    string    Execution Parameters
  result.value.testcases.[N].test_feature
    string    Analysis Domain
  result.value.testcases.[N].is_contract_testcase
    integer    Indicates whether a case is a contract case. 0, no; 1, yes.
  result.value.testcases.[N].time_cost
    number    Total Duration
  result.value.testcases.[N].be_auto_type_time
    string    Record the time when the case type is changed from non-automation to automation.
  result.value.testcases.[N].compare_number
    string    Matching Case No.
  result.value.testcases.[N].scene_flag
    string    Scenario ID
  result.value.testcases.[N].base_flag
    string    Base Flag
  result.value.testcases.[N].para_validator
    string    Indicates whether a case is generated from the YAML file. The default value is false.
  result.value.testcases.[N].knet_node_id
    string    knet node id
  result.value.testcases.[N].last_exe_author
    string    Last Executed By
  result.value.testcases.[N].cloud_carrier
    string    Carriers
  result.value.testcases.[N].market_place
    string    Application market
  result.value.testcases.[N].test_mind_id
    string    Brain map ID.
  result.value.testcases.[N].test_mind_url
    string    Brain Map URL
  result.value.testcases.[N].commit_url
    string    git commit url
  result.value.testcases.[N].test_pattern_number
    string    Test Mode No.
  result.value.testcases.[N].test_factor_number
    string    Test Factor Number
  result.value.testcases.[N].status_code
    string    Status Code
  result.value.testcases.[N].result_code
    string    Result Code
  result.value.testcases.[N].release_id
    string    Iteration ID
  result.value.testcases.[N].label_id
    string    Label ID
  result.value.testcases.[N].labels.[N].uri
    string    uri
  result.value.testcases.[N].labels.[N].region
    string    region id
  result.value.testcases.[N].labels.[N].label_name
    string    label name
  result.value.testcases.[N].labels.[N].service_type
    string    Service type
  result.value.testcases.[N].labels.[N].resource_type
    string    Resource type (TestCase, case; Task, test suite)
  result.value.testcases.[N].labels.[N].project_id
    string    Project ID
  result.value.testcases.[N].module_id
    string    Module ID
  result.value.testcases.[N].module_name
    string    Module Name
  result.value.testcases.[N].module_path
    string    Module path
  result.value.testcases.[N].module_path_name
    string    Module Path Name
  result.value.testcases.[N].execute_latest_time
    string    Last Execution Time
  result.value.testcases.[N].execute_duration
    string    Execution Duration
  result.value.testcases.[N].execute_times
    integer    Execution Times
  result.value.testcases.[N].is_keyword
    integer    Key Case
  result.value.testcases.[N].release_dev
    string    Test Version
  result.value.testcases.[N].new_created
    string    Whether a case is added by the user
  result.value.testcases.[N].project_uuid
    string    Project ID
  result.value.testcases.[N].creation_version_name
    string    Create a version name and add fields to the original logic marshall.
  result.value.testcases.[N].feature_path
    string    Feature path. Fields are added to the original logic marshall.
  result.value.testcases.[N].testcase_uri
    string    Entity test case Uri, IteratorTestCase field
  result.value.testcases.[N].owner_name
    string    Handler Name
  result.value.testcases.[N].iterator_case_uri
    string    Iterator Case Uri, IteratorTestCase field
  result.value.testcases.[N].script_link
    string    scriptLink
  result.value.testcases.[N].custom_field_1
    string    Custom Field 1
  result.value.testcases.[N].custom_field_2
    string    Custom Field 2
  result.value.testcases.[N].custom_field_3
    string    Custom Field 3
  result.value.testcases.[N].custom_field_4
    string    Custom Field 4
  result.value.testcases.[N].custom_field_5
    string    Custom Field 5
  result.value.testcases.[N].custom_field_6
    string    Custom Field 6
  result.value.testcases.[N].custom_field_7
    string    Custom Field 7
  result.value.testcases.[N].custom_field_8
    string    Custom Field 8
  result.value.testcases.[N].custom_field_9
    string    Custom Field 9
  result.value.testcases.[N].custom_field_10
    string    Custom Field 10
  result.value.testcases.[N].custom_field_11
    string    Custom Field 11
  result.value.testcases.[N].custom_field_12
    string    Custom Field 12
  result.value.testcases.[N].custom_field_13
    string    Custom Field 13
  result.value.testcases.[N].custom_field_14
    string    Custom Field 14
  result.value.testcases.[N].custom_field_15
    string    Custom Field 15
  result.value.testcases.[N].custom_field_16
    string    Custom Field 16
  result.value.testcases.[N].custom_field_17
    string    Custom Field 17
  result.value.testcases.[N].custom_field_18
    string    Custom Field 18
  result.value.testcases.[N].custom_field_19
    string    Custom Field 19
  result.value.testcases.[N].custom_field_20
    string    Custom Field 20
  result.value.testcases.[N].custom_field_21
    string    Custom Field 21
  result.value.testcases.[N].custom_field_22
    string    Custom Field 22
  result.value.testcases.[N].custom_field_23
    string    Custom Field 23
  result.value.testcases.[N].custom_field_24
    string    Custom Field 24
  result.value.testcases.[N].custom_field_25
    string    Custom Field 25
  result.value.total_count
    integer    Total number of cases
  result.reason
    string    Content of a service failure message. This parameter is available only for internal interfaces.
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
      "case_status_map": {
        "{*}": 0
      },
      "designing": 1,
      "finished": 1,
      "new_create": 1,
      "test_case_num": 1,
      "testcases": [
        ""
      ],
      "testing": 1,
      "total_count": 1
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
