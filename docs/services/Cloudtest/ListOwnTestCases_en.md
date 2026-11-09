# ListOwnTestCases

Obtain the test case whose owner is yourself.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/current-user/testcases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --page_no
    required    integer    query    Current Page
  --page_size
    required    integer    query    Number of records on each page
  --keyword
    optional    string    query    Keyword query, case name or ID
  --sort_field
    optional    string    query    Sorting Field
  --sort_type
    optional    string    query    Sort By
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListOwnTestCases --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListOwnTestCases --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "query": {
    "keyword": "value",
    "page_no": 1,
    "page_size": 1,
    "sort_field": "value",
    "sort_type": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListOwnTestCases --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Resource URI
  result.value.[N].type
    string    Resource type
  result.value.[N].author
    string    Created By
  result.value.[N].name
    string    Name
  result.value.[N].rank
    integer    Levels
  result.value.[N].preparation
    string    Preconditions
  result.value.[N].remark
    string    Remarks
  result.value.[N].stage
    string    Test Phase
  result.value.[N].activity
    string    Type of test
  result.value.[N].keywords
    string    Key words
  result.value.[N].market
    string    apitest Mark whether the code has been committed
  result.value.[N].designer
    string    Designers
  result.value.[N].tags
    string    Labels
  result.value.[N].execute_parameter
    string    Execution Parameters
  result.value.[N].region
    string    Logical region
  result.value.[N].owner
    string    Handler ID, which is specified by the IteratorTestCase field.
  result.value.[N].last_modifier
    string    Last Modified By
  result.value.[N].last_modified
    string    Last modification time.
  result.value.[N].last_modified_timestamp
    integer    Modification Time Timestamp
  result.value.[N].last_change_time
    string    Last Change Time
  result.value.[N].version_uri
    string    Version URI
  result.value.[N].origin_uri
    string    Source Resource URI
  result.value.[N].parent_uri
    string    Parent Resource URI
  result.value.[N].parent_path
    string    Parent Resource Path
  result.value.[N].creation_version_uri
    string    Create Version URI
  result.value.[N].creation_date
    string    Creation Time
  result.value.[N].creation_date_timestamp
    integer    Creation Time Timestamp
  result.value.[N].author_name
    string    Creator Name
  result.value.[N].comment
    string    Remarks
  result.value.[N].number
    string    Numbering
  result.value.[N].case_type
    integer    Case Type
  result.value.[N].platform_type
    integer    Execution Platform Type
  result.value.[N].service_type
    integer    Type of service
  result.value.[N].service_type_name
    string    Service Type Name
  result.value.[N].test_type
    integer    Type of test
  result.value.[N].test_type_name
    string    Test Type Name
  result.value.[N].design_note
    string    DESIGN DESCRIPTION
  result.value.[N].test_step
    string    Test Procedure
  result.value.[N].expect_output
    string    Desired outcome
  result.value.[N].env_type
    string    Test Environment Type
  result.value.[N].exe_platform
    string    Execution Platform
  result.value.[N].testcase_project
    string    Test Engineering
  result.value.[N].svn_script_path
    string    Script Path
  result.value.[N].map_restrict
    string    Constraints
  result.value.[N].network_script_name
    string    Network Script Name
  result.value.[N].auto_type
    integer    Automation type. 0, non-automation 1, automation
  result.value.[N].to_be_auto_exec
    integer    be executed automatically
  result.value.[N].last_result
    string    Last Result
  result.value.[N].last_result_uri
    string    Last Result Uri
  result.value.[N].feature_uri
    string    Directory Uri
  result.value.[N].feature_name
    string    Directory name
  result.value.[N].interface_name
    string    Test Interface Name
  result.value.[N].snp_no
    string    Network problem ID
  result.value.[N].dr_relation_id
    string    Associated Requirement No.
  result.value.[N].issue_name
    string    Requirement Name
  result.value.[N].test_base_num
    string    Test Base
  result.value.[N].automatically_executed
    integer    Whether the task is automatically executed
  result.value.[N].first_execute_time
    string    First Execution Time
  result.value.[N].detect_type
    string    Detection Type
  result.value.[N].execute_param
    string    Execution Parameters
  result.value.[N].test_feature
    string    Analysis Domain
  result.value.[N].is_contract_testcase
    integer    Indicates whether a case is a contract case. 0, no; 1, yes.
  result.value.[N].time_cost
    number    Total Duration
  result.value.[N].be_auto_type_time
    string    Record the time when the case type is changed from non-automation to automation.
  result.value.[N].compare_number
    string    Matching Case No.
  result.value.[N].scene_flag
    string    Scenario ID
  result.value.[N].base_flag
    string    Base Flag
  result.value.[N].para_validator
    string    Indicates whether a case is generated from the YAML file. The default value is false.
  result.value.[N].knet_node_id
    string    knet node id
  result.value.[N].last_exe_author
    string    Last Executed By
  result.value.[N].cloud_carrier
    string    Carriers
  result.value.[N].market_place
    string    Application market
  result.value.[N].test_mind_id
    string    Brain map ID.
  result.value.[N].test_mind_url
    string    Brain Map URL
  result.value.[N].commit_url
    string    git commit url
  result.value.[N].test_pattern_number
    string    Test Mode No.
  result.value.[N].test_factor_number
    string    Test Factor Number
  result.value.[N].status_code
    string    Status Code
  result.value.[N].result_code
    string    Result Code
  result.value.[N].release_id
    string    Iteration ID
  result.value.[N].label_id
    string    Label ID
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
  result.value.[N].module_id
    string    Module ID
  result.value.[N].module_name
    string    Module Name
  result.value.[N].module_path
    string    Module path
  result.value.[N].module_path_name
    string    Module Path Name
  result.value.[N].execute_latest_time
    string    Last Execution Time
  result.value.[N].execute_duration
    string    Execution Duration
  result.value.[N].execute_times
    integer    Execution Times
  result.value.[N].is_keyword
    integer    Key Case
  result.value.[N].release_dev
    string    Test Version
  result.value.[N].new_created
    string    Whether a case is added by the user
  result.value.[N].project_uuid
    string    Project ID
  result.value.[N].creation_version_name
    string    Create a version name and add fields to the original logic marshall.
  result.value.[N].feature_path
    string    Feature path. Fields are added to the original logic marshall.
  result.value.[N].testcase_uri
    string    Entity test case Uri, IteratorTestCase field
  result.value.[N].owner_name
    string    Handler Name
  result.value.[N].iterator_case_uri
    string    Iterator Case Uri, IteratorTestCase field
  result.value.[N].script_link
    string    scriptLink
  result.value.[N].custom_field_1
    string    Custom Field 1
  result.value.[N].custom_field_2
    string    Custom Field 2
  result.value.[N].custom_field_3
    string    Custom Field 3
  result.value.[N].custom_field_4
    string    Custom Field 4
  result.value.[N].custom_field_5
    string    Custom Field 5
  result.value.[N].custom_field_6
    string    Custom Field 6
  result.value.[N].custom_field_7
    string    Custom Field 7
  result.value.[N].custom_field_8
    string    Custom Field 8
  result.value.[N].custom_field_9
    string    Custom Field 9
  result.value.[N].custom_field_10
    string    Custom Field 10
  result.value.[N].custom_field_11
    string    Custom Field 11
  result.value.[N].custom_field_12
    string    Custom Field 12
  result.value.[N].custom_field_13
    string    Custom Field 13
  result.value.[N].custom_field_14
    string    Custom Field 14
  result.value.[N].custom_field_15
    string    Custom Field 15
  result.value.[N].custom_field_16
    string    Custom Field 16
  result.value.[N].custom_field_17
    string    Custom Field 17
  result.value.[N].custom_field_18
    string    Custom Field 18
  result.value.[N].custom_field_19
    string    Custom Field 19
  result.value.[N].custom_field_20
    string    Custom Field 20
  result.value.[N].custom_field_21
    string    Custom Field 21
  result.value.[N].custom_field_22
    string    Custom Field 22
  result.value.[N].custom_field_23
    string    Custom Field 23
  result.value.[N].custom_field_24
    string    Custom Field 24
  result.value.[N].custom_field_25
    string    Custom Field 25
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
        "activity": "1",
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "auto_type": 1,
        "automatically_executed": 1,
        "base_flag": "true",
        "be_auto_type_time": "string",
        "case_type": 0,
        "cloud_carrier": "The Market",
        "comment": "Remarks",
        "commit_url": "string",
        "compare_number": "api",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_name": "111111",
        "creation_version_uri": "001s16gt68e",
        "custom_field_1": "Custom Field 1",
        "custom_field_10": "Custom Field 10",
        "custom_field_11": "Custom Field 11",
        "custom_field_12": "Custom Field 12",
        "custom_field_13": "Custom Field 13",
        "custom_field_14": "Custom Field 14",
        "custom_field_15": "Custom Field 15",
        "custom_field_16": "Custom Field 16",
        "custom_field_17": "Custom Field 17",
        "custom_field_18": "Custom Field 18",
        "custom_field_19": "Custom Field 19",
        "custom_field_2": "Custom Field 2",
        "custom_field_20": "Custom Field 20",
        "custom_field_21": "Custom Field 21",
        "custom_field_22": "Custom Field 22",
        "custom_field_23": "Custom Field 23",
        "custom_field_24": "Custom Field 24",
        "custom_field_25": "Custom Field 25",
        "custom_field_3": "Custom Field 3",
        "custom_field_4": "Custom Field 4",
        "custom_field_5": "Custom Field 5",
        "custom_field_6": "Custom Field 6",
        "custom_field_7": "Custom Field 7",
        "custom_field_8": "Custom Field 8",
        "custom_field_9": "Custom Field 9",
        "design_note": "The Market",
        "designer": "Zhang San",
        "detect_type": "15",
        "dr_relation_id": "20830062657;20830062217;DTS999999AAAA9999",
        "env_type": "TestAPI_h8eXDPryNiOsEBGvSG32",
        "exe_platform": "apitest",
        "execute_duration": "00:00:09",
        "execute_latest_time": "string",
        "execute_param": "6",
        "execute_parameter": "{a:123,b:456,c:'edit'}",
        "execute_times": 46,
        "expect_output": "The test result is pass.",
        "feature_name": "AAAA",
        "feature_path": "/00qs9tk745m/00qs9tlpv6r/00ssqnpuji0/",
        "feature_uri": "004sobn0n0t1",
        "first_execute_time": "string",
        "interface_name": "DtsInfoByNoPOST",
        "is_contract_testcase": 1,
        "is_keyword": 1,
        "issue_name": "Demands",
        "iterator_case_uri": "00qs9tlpv6r",
        "keywords": "Use Cases",
        "knet_node_id": "id",
        "label_id": "46a5dbfd770f445da87b1a50ee37a86b",
        "labels": "46a5dbfd770f445da87b1a50ee37a86b",
        "last_change_time": "string",
        "last_exe_author": "Li Si",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "last_result": "Unavailable",
        "last_result_uri": "001snptba6m1",
        "map_restrict": "api",
        "market": "1",
        "market_place": "marketplace",
        "module_id": "60ace553eaf7c955f8cf1615",
        "module_name": "Module Name",
        "module_path": "id1/id2",
        "module_path_name": "Module 1/Module 2",
        "name": "Name",
        "network_script_name": "scripts.runs.CheckTestHomePage.java",
        "new_created": "1",
        "number": "Numbering",
        "origin_uri": "001rv5i9u14",
        "owner": "Zhang San",
        "owner_name": "Zhang San",
        "para_validator": "true",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "platform_type": 0,
        "preparation": "Has test rights.",
        "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
        "rank": 1,
        "region": "cn-north-7",
        "release_dev": "fd89a8d9dce64c54ade3d7fc9d6cd2dd",
        "release_id": "9374510",
        "remark": "3",
        "result_code": "4sfsd82e",
        "scene_flag": "Debugging Case",
        "script_link": "Linking",
        "service_type": 0,
        "service_type_name": "Manual test",
        "snp_no": "DTS999999AAAA9999",
        "stage": "3",
        "status_code": "4sfsd82e",
        "svn_script_path": "ApiTest/Test(API)_Alpha/src/scripts/user/script.java",
        "tags": "aa,bb",
        "test_base_num": "12",
        "test_factor_number": "4sfsd82e",
        "test_feature": "The Market",
        "test_mind_id": "402882e172c12ee60172c1b4642900c99",
        "test_mind_url": "string",
        "test_pattern_number": "402882e",
        "test_step": "1. Click Automatic Test.",
        "test_type": 1,
        "test_type_name": "Functional Tests",
        "testcase_project": "1",
        "testcase_uri": "00ssqnpuji0",
        "time_cost": 5000,
        "to_be_auto_exec": 0,
        "type": "TestVersion",
        "uri": "001s16gt6q5",
        "version_uri": "001s16gt68e"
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
