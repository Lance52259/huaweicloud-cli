# ShowTestCase

Querying case details

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/testcases/{{testcase_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --testcase_id
    required    string    path    Testcase id
  --is_recycle
    optional    boolean    query    Recycle Bin Resource
  --project_uuid
    optional    string    query    Project UUID
  --refresh
    optional    boolean    query    Whether to refresh the cache
  --task_uri
    optional    string    query    task uri
  --version_uri
    optional    string    query    Branch uri
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ShowTestCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ShowTestCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "testcase_id": "value"
  },
  "query": {
    "is_recycle": true,
    "project_uuid": "value",
    "refresh": true,
    "task_uri": "value",
    "version_uri": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ShowTestCase --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the actual total number of records, the value is 0. This parameter is available only for pagination requests.
  result.value.uri
    string    Resource URI
  result.value.type
    string    Resource Type
  result.value.author
    string    Creator
  result.value.name
    string    Name
  result.value.rank
    integer    Level
  result.value.preparation
    string    Prerequisite
  result.value.remark
    string    Remarks
  result.value.stage
    string    Test phase
  result.value.activity
    string    Test Type
  result.value.keywords
    string    Keyword
  result.value.market
    string    apitest flag indicating whether the code has been committed
  result.value.designer
    string    Designed by
  result.value.tags
    string    Labels
  result.value.execute_parameter
    string    Execution Parameters
  result.value.region
    string    Logical region
  result.value.owner
    string    Owner id，IteratorTestCase field
  result.value.issue.id
    string    ID
  result.value.issue.name
    string    Name
  result.value.issue.path
    string    Path
  result.value.issue.tracker_name
    string    Tracker name
  result.value.last_modifier
    string    Last Modified By
  result.value.last_modified
    string    Last Modification Time
  result.value.last_modified_timestamp
    integer    Last Modification Timestamp
  result.value.last_change_time
    string    Last Change Time
  result.value.version_uri
    string    Version URI
  result.value.origin_uri
    string    Source Resource URI
  result.value.parent_uri
    string    Parent Resource URI
  result.value.parent_path
    string    Parent Resource Path
  result.value.creation_version_uri
    string    Creation Version URI
  result.value.creation_date
    string    Creation Date
  result.value.creation_date_timestamp
    integer    Creation date Timestamp
  result.value.author_name
    string    Creator Name
  result.value.comment
    string    Remarks
  result.value.number
    string    number
  result.value.case_type
    integer    Case Type
  result.value.platform_type
    integer    Execution Platform Type
  result.value.service_type
    integer    Service Type
  result.value.service_type_name
    string    Service Type Name
  result.value.test_type
    integer    Test Type
  result.value.test_type_name
    string    Test Type Name
  result.value.design_note
    string    Design Description
  result.value.test_step
    string    Test Procedure
  result.value.expect_output
    string    Expected Result
  result.value.env_type
    string    Test Environment Type
  result.value.exe_platform
    string    Execution platform
  result.value.testcase_project
    string    Test project
  result.value.svn_script_path
    string    Script path
  result.value.map_restrict
    string    Constraints
  result.value.network_script_name
    string    Network Script Name
  result.value.auto_type
    integer    Automation Type，Non-automated:0, automation:1
  result.value.to_be_auto_exec
    integer    Automatic execution
  result.value.last_result
    string    Last result
  result.value.last_result_uri
    string    Last Result Uri
  result.value.feature_uri
    string    Directory URI
  result.value.feature_name
    string    Directory Name
  result.value.interface_name
    string    Test Interface Name
  result.value.snp_no
    string    Network Problem ID
  result.value.dr_relation_id
    string    Associated Requirement Numbe
  result.value.issue_name
    string    Requirement Name
  result.value.test_base_num
    string    Test Base Number
  result.value.automatically_executed
    integer    Automatic execution or not
  result.value.first_execute_time
    string    First Execution Time
  result.value.detect_type
    string    Detection Type
  result.value.execute_param
    string    Execution Parameters
  result.value.test_feature
    string    Analysis Domain
  result.value.is_contract_testcase
    integer    Indicates whether a contract testcase is used.，0:Indicates a non-contractual test case, 1：Represents a contract test case
  result.value.time_cost
    number    time cost
  result.value.be_auto_type_time
    string    Record the time when the test case is changed from non-automatic to automatic.
  result.value.compare_number
    string    Pairing case number
  result.value.scene_flag
    string    Scenario ID
  result.value.base_flag
    string    Scenario ID
  result.value.para_validator
    string    Check whether test cases are generated from YAML fil，Default is false
  result.value.knet_node_id
    string    knet node id
  result.value.last_exe_author
    string    Last Execution Use
  result.value.cloud_carrier
    string    Carrier
  result.value.market_place
    string    Market Place
  result.value.test_mind_id
    string    Brain map ID
  result.value.test_mind_url
    string    Brain map URI
  result.value.commit_url
    string    Git submission URL
  result.value.test_pattern_number
    string    Test mode numbe
  result.value.test_factor_number
    string    Test factor number
  result.value.status_code
    string    Status Code
  result.value.result_code
    string    Result Code
  result.value.release_id
    string    Iteration ID
  result.value.label_id
    string    Label ID
  result.value.labels.[N].uri
    string    uri
  result.value.labels.[N].region
    string    region id
  result.value.labels.[N].label_name
    string    label name
  result.value.labels.[N].service_type
    string    Service type
  result.value.labels.[N].resource_type
    string    Resource type (TestCase, case; Task, test suite)
  result.value.labels.[N].project_id
    string    Project ID
  result.value.module_id
    string    Module ID
  result.value.module_name
    string    Module Name
  result.value.module_path
    string    Module Path
  result.value.module_path_name
    string    Module path name
  result.value.execute_latest_time
    string    Last Execution Time
  result.value.execute_duration
    string    Execution Duration
  result.value.execute_times
    integer    Execution Times
  result.value.is_keyword
    integer    Key Test Case or Not
  result.value.release_dev
    string    Test Version Numbe
  result.value.new_created
    string    Indicates whether to add a test case
  result.value.project_uuid
    string    Project UUID
  result.value.creation_version_name
    string    Create a version name.
  result.value.feature_path
    string    Feature path
  result.value.testcase_uri
    string    Entity case Uri, IteratorTestCase field
  result.value.owner_name
    string    Owner name
  result.value.iterator_case_uri
    string    Iteration case Uri，IteratorTestCase field
  result.value.script_link
    string    script Link
  result.value.custom_field_1
    string    Custom Field 1
  result.value.custom_field_2
    string    Custom Field 2
  result.value.custom_field_3
    string    Custom Field 3
  result.value.custom_field_4
    string    Custom Field 4
  result.value.custom_field_5
    string    Custom Field 5
  result.value.custom_field_6
    string    Custom Field 6
  result.value.custom_field_7
    string    Custom Field 7
  result.value.custom_field_8
    string    Custom Field 8
  result.value.custom_field_9
    string    Custom Field 9
  result.value.custom_field_10
    string    Custom Field 10
  result.value.custom_field_11
    string    Custom Field 11
  result.value.custom_field_12
    string    Custom Field 12
  result.value.custom_field_13
    string    Custom Field 13
  result.value.custom_field_14
    string    Custom Field 14
  result.value.custom_field_15
    string    Custom Field 15
  result.value.custom_field_16
    string    Custom Field 16
  result.value.custom_field_17
    string    Custom Field 17
  result.value.custom_field_18
    string    Custom Field 18
  result.value.custom_field_19
    string    Custom Field 19
  result.value.custom_field_20
    string    Custom Field 20
  result.value.custom_field_21
    string    Custom Field 21
  result.value.custom_field_22
    string    Custom Field 22
  result.value.custom_field_23
    string    Custom Field 23
  result.value.custom_field_24
    string    Custom Field 24
  result.value.custom_field_25
    string    Custom Field 25
  result.value.last_modifier_name
    string    Last modifier name
  result.value.version_name
    string    iteration
  result.value.steps.[N].test_step
    string    Test Procedure
  result.value.steps.[N].expect_result
    string    Expected Result
  result.value.associate_defect
    boolean    Associated Defects
  result.value.associate_issue
    boolean    Associated Requirement
  result.value.defect_list.[N].id
    string    ID
  result.value.defect_list.[N].name
    string    Name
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
      "activity": "1",
      "associate_defect": false,
      "associate_issue": false,
      "author": "efdb403066474ab08836b9eeaaa23bca",
      "author_name": "Bob",
      "auto_type": 1,
      "automatically_executed": 1,
      "base_flag": "true",
      "be_auto_type_time": "string",
      "case_type": 0,
      "cloud_carrier": "A",
      "comment": "xxx",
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
      "defect_list": [
        {
          "id": "id",
          "name": "name"
        }
      ],
      "design_note": "xxx",
      "designer": "Bob",
      "detect_type": "15",
      "dr_relation_id": "20830062657;20830062217;DTS999999AAAA9999",
      "env_type": "TestAPI_h8eXDPryNiOsEBGvSG32",
      "exe_platform": "apitest",
      "execute_duration": "00:00:09",
      "execute_latest_time": "string",
      "execute_param": "6",
      "execute_parameter": "{a:123,b:456,c:'edit'}",
      "execute_times": 46,
      "expect_output": "The test case result is pass",
      "feature_name": "Directory Name 01",
      "feature_path": "/00qs9tk745m/00qs9tlpv6r/00ssqnpuji0/",
      "feature_uri": "004sobn0n0t1",
      "first_execute_time": "string",
      "interface_name": "DtsInfoByNoPOST",
      "is_contract_testcase": 1,
      "is_keyword": 1,
      "issue": {
        "id": "id",
        "name": "name",
        "path": "xxx,xxx,xxx",
        "tracker_name": "Story"
      },
      "issue_name": "Requirement 1",
      "iterator_case_uri": "00qs9tlpv6r",
      "keywords": "Test Case",
      "knet_node_id": "id",
      "label_id": "46a5dbfd770f445da87b1a50ee37a86b",
      "labels": [
        {
          "uri": "004sobn0n0t2"
        },
        {
          "uri": "004sobn0n0t3"
        }
      ],
      "last_change_time": "string",
      "last_exe_author": "Anna",
      "last_modified": "string",
      "last_modified_timestamp": 1660617231016,
      "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
      "last_modifier_name": "Bob",
      "last_result": "Unavailable",
      "last_result_uri": "001snptba6m1",
      "map_restrict": "api",
      "market": "1",
      "market_place": "marketplace",
      "module_id": "60ace553eaf7c955f8cf1615",
      "module_name": "Module A",
      "module_path": "id1/id2",
      "module_path_name": "Module1/Module2",
      "name": "Bob",
      "network_script_name": "scripts.runs.CheckTestHomePage.java",
      "new_created": "1",
      "number": "number1",
      "origin_uri": "001rv5i9u14",
      "owner": "Bob",
      "owner_name": "Bob",
      "para_validator": "true",
      "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
      "parent_uri": "001s16gt68e",
      "platform_type": 0,
      "preparation": "Have the test permission.",
      "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
      "rank": 1,
      "region": "cn-north-7",
      "release_dev": "fd89a8d9dce64c54ade3d7fc9d6cd2dd",
      "release_id": "9374510",
      "remark": "3",
      "result_code": "4sfsd82e",
      "scene_flag": "Debugging Case",
      "script_link": "link",
      "service_type": 0,
      "service_type_name": "Manual test",
      "snp_no": "DTS999999AAAA9999",
      "stage": "3",
      "status_code": "4sfsd82e",
      "steps": [
        {
          "expect_result": "\u003cp\u003eExpected Result ：\u003c/p\u003e",
          "test_step": "\u003cp\u003eStep Description：\u003c/p\u003e"
        }
      ],
      "svn_script_path": "ApiTest/Test(API)_Alpha/src/scripts/user/script.java",
      "tags": "aa,bb",
      "test_base_num": "12",
      "test_factor_number": "4sfsd82e",
      "test_feature": "market",
      "test_mind_id": "402882e172c12ee60172c1b4642900c99",
      "test_mind_url": "string",
      "test_pattern_number": "402882e",
      "test_step": "1、Click Auto Test.",
      "test_type": 1,
      "test_type_name": "Test Type Name",
      "testcase_project": "1",
      "testcase_uri": "00ssqnpuji0",
      "time_cost": 5000,
      "to_be_auto_exec": 0,
      "type": "TestVersion",
      "uri": "001s16gt6q5",
      "version_name": "iteration 1",
      "version_uri": "001s16gt68e"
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
