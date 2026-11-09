# CreateVersionTestCase

Create a test case in a branch or test plan.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/versions/{{version_id}}/testcases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --version_id
    required    string    path    Branch or iteration URI
  --name
    required    string    body    Name
  --activity
    optional    string    body    Type of test
  --add_to_iterator
    optional    string    body    Add external requirements to the iteration ID.
  --attachments.[N].doc_id
    optional    string    body    Document ID.
  --attachments.[N].file_name
    optional    string    body    Filenames
  --attachments.[N].file_path
    optional    string    body    File Path
  --attachments.[N].file_size
    optional    string    body    File size
  --attachments.[N].file_type
    optional    string    body    Document Type
  --attachments.[N].override
    optional    boolean    body    Whether the attachment is to be overwritten
  --attachments.[N].override_id
    optional    string    body    Duplicate Case ID
  --attachments.[N].related_type
    optional    string    body    Related Type
  --attachments.[N].storage_system
    optional    string    body    Differentiate between file storage systems
  --attachments.[N].store_file_name
    optional    string    body    Save File Name
  --attachments.[N].system_type
    optional    string    body    System Differentiation
  --author
    optional    string    body    Created By
  --auto_type
    optional    integer    body    Automation type. 0, non-automation 1, automation
  --automatically_executed
    optional    integer    body    Whether the task is automatically executed
  --base_flag
    optional    string    body    Scenario ID
  --be_auto_type_time
    optional    string    body    Record the time when the case type is changed from non-automation to automation.
  --case_type
    optional    integer    body    Case Type
  --cloud_carrier
    optional    string    body    Carriers
  --commit_url
    optional    string    body    git commit url
  --compare_number
    optional    string    body    Matching Case No.
  --creation_version_uri
    optional    string    body    Create Version Uri
  --custom_field_1
    optional    string    body    Custom Field 1
  --custom_field_10
    optional    string    body    Custom Field 10
  --custom_field_11
    optional    string    body    Custom Field 11
  --custom_field_12
    optional    string    body    Custom Field 12
  --custom_field_13
    optional    string    body    Custom Field 13
  --custom_field_14
    optional    string    body    Custom Field 14
  --custom_field_15
    optional    string    body    Custom Field 15
  --custom_field_16
    optional    string    body    Custom Field 16
  --custom_field_17
    optional    string    body    Custom Field 17
  --custom_field_18
    optional    string    body    Custom Field 18
  --custom_field_19
    optional    string    body    Custom Field 19
  --custom_field_2
    optional    string    body    Custom Field 2
  --custom_field_20
    optional    string    body    Custom Field 20
  --custom_field_21
    optional    string    body    Custom Field 21
  --custom_field_22
    optional    string    body    Custom Field 22
  --custom_field_23
    optional    string    body    Custom Field 23
  --custom_field_24
    optional    string    body    Custom Field 24
  --custom_field_25
    optional    string    body    Custom Field 25
  --custom_field_3
    optional    string    body    Custom Field 3
  --custom_field_4
    optional    string    body    Custom Field 4
  --custom_field_5
    optional    string    body    Custom Field 5
  --custom_field_6
    optional    string    body    Custom Field 6
  --custom_field_7
    optional    string    body    Custom Field 7
  --custom_field_8
    optional    string    body    Custom Field 8
  --custom_field_9
    optional    string    body    Custom Field 9
  --design_note
    optional    string    body    DESIGN DESCRIPTION
  --designer
    optional    string    body    Designers
  --detect_type
    optional    string    body    Detection Type
  --dr_relation_id
    optional    string    body    Associated Requirement No.
  --env_type
    optional    string    body    Test Environment Type
  --exe_platform
    optional    string    body    Execution Platform
  --execute_duration
    optional    string    body    Execution Duration
  --execute_latest_time
    optional    string    body    Last Execution Time
  --execute_param
    optional    string    body    Execution Parameters
  --execute_parameter
    optional    string    body    Execution Parameters
  --expect_output
    optional    string    body    Desired outcome
  --feature_uri
    optional    string    body    Directory Uri
  --first_execute_time
    optional    string    body    First Execution Time
  --interface_name
    optional    string    body    Test Interface Name
  --is_contract_testcase
    optional    integer    body    Indicates whether a case is a contract case. 0, no; 1, yes.
  --is_keyword
    optional    integer    body    Key Case
  --keywords
    optional    string    body    Key words
  --knet_node_id
    optional    string    body    knet node id
  --label_id
    optional    string    body    Label ID
  --label_names.[N]
    optional    array<string>    body    List of label names during external case operations.
  --last_exe_author
    optional    string    body    Last Executed By
  --last_result
    optional    string    body    Last Result
  --last_result_uri
    optional    string    body    Last Result Uri
  --map_restrict
    optional    string    body    Constraints
  --market
    optional    string    body    apitest Mark whether the code has been committed
  --market_place
    optional    string    body    Application market
  --module_id
    optional    string    body    Module ID
  --need_update_relation
    optional    string    body    Modify Association
  --network_script_name
    optional    string    body    Network Script Name
  --new_created
    optional    integer    body    Whether a case is added by the user
  --number
    optional    string    body    Case No.
  --only_change_script
    optional    string    body    Externally, only the Java script path identifier of the interface case is updated.
  --owner
    optional    string    body    Handler
  --para_validator
    optional    string    body    Indicates whether a case is generated from the YAML file. The default value is false.
  --platform_type
    optional    integer    body    Execution Platform Type
  --preparation
    optional    string    body    Preconditions
  --project_uuid
    optional    string    body    Project ID. The project ID is used externally, and the default value is used internally.
  --rank
    optional    integer    body    Case Level
  --region
    optional    string    body    Logical region. Use the actual region of the public cloud externally and use the default value internally.
  --relate_type
    optional    string    body    External Associated Resource Type
  --release_dev
    optional    string    body    Test Version
  --release_id
    optional    string    body    Iteration ID
  --remark
    optional    string    body    Remarks
  --result_code
    optional    string    body    Result Code
  --scene_flag
    optional    string    body    Scenario ID
  --service_type
    optional    integer    body    Type of service
  --snp_no
    optional    string    body    Network problem ID
  --stage
    optional    string    body    Test Phase
  --status_code
    optional    string    body    Status Code
  --steps.[N].expect_result
    optional    string    body    Expected Result
  --steps.[N].step_actual
    optional    string    body    Actual result of the step
  --steps.[N].step_result
    optional    string    body    Step Results
  --steps.[N].test_step
    optional    string    body    Test Procedure
  --svn_script_path
    optional    string    body    Script Path
  --tags
    optional    string    body    Labels
  --test_base_num
    optional    string    body    Test Base
  --test_factor_number
    optional    string    body    Test Factor Number
  --test_feature
    optional    string    body    Analysis Domain
  --test_mind_id
    optional    string    body    Brain map ID.
  --test_mind_url
    optional    string    body    Brain Map URL
  --test_pattern_number
    optional    string    body    Test Mode No.
  --test_step
    optional    string    body    Test Procedure
  --test_type
    optional    integer    body    Type of test
  --testcase_project
    optional    string    body    Test Engineering
  --time_cost
    optional    number    body    Total Duration
  --to_be_auto_exec
    optional    integer    body    be executed automatically
  --version_uri
    optional    string    body    Branch or iteration URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest CreateVersionTestCase --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest CreateVersionTestCase --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "activity": "1",
    "add_to_iterator": "true",
    "attachments": [
      {
        "doc_id": "ab7e0beacc35468da8e265b43404296e",
        "file_name": "Version migration_sourcePaths.txt",
        "file_path": "attachment-cache/ab7e0beacc35468da8e265b43404296e/1626680359242499375.txt",
        "file_size": "11kb",
        "file_type": "txt",
        "override": false,
        "override_id": "00003e34cb494be48038bbf6edcf41f7",
        "related_type": "0",
        "storage_system": "obs",
        "store_file_name": "1626680359242499375.txt",
        "system_type": "docman or testman"
      }
    ],
    "author": "Zhang San",
    "auto_type": 1,
    "automatically_executed": 1,
    "base_flag": "true",
    "be_auto_type_time": "string",
    "case_type": 0,
    "cloud_carrier": "The Market",
    "commit_url": "string",
    "compare_number": "api",
    "creation_version_uri": "001rvc8k178",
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
    "env_type": "API_h8eXDPryNiOsEBGvSG32",
    "exe_platform": "apitest",
    "execute_duration": "00:00:09",
    "execute_latest_time": "string",
    "execute_param": "6",
    "execute_parameter": "{a:123,b:456,c:'edit'}",
    "expect_output": "The test result is pass.",
    "feature_uri": "004sobn0n0t1",
    "first_execute_time": "string",
    "interface_name": "DtsInfoByNoPOST",
    "is_contract_testcase": 1,
    "is_keyword": 1,
    "keywords": "Use Cases",
    "knet_node_id": "id",
    "label_id": "46a5dbfd770f445da87b1a50ee37a86b",
    "label_names": [
      {}
    ],
    "last_exe_author": "Li Si",
    "last_result": "Unavailable",
    "last_result_uri": "001snptba6m1",
    "map_restrict": "api",
    "market": "1",
    "market_place": "marketplace",
    "module_id": "60ace553eaf7c955f8cf1615",
    "name": "Use Cases",
    "need_update_relation": "true",
    "network_script_name": "scripts.runs.CheckTestHomePage.java",
    "new_created": 1,
    "number": "Case No.： -Copy-bbe028df",
    "only_change_script": "true",
    "owner": "zhaoxu001",
    "para_validator": "true",
    "platform_type": 0,
    "preparation": "Has test rights.",
    "project_uuid": "0000dbab7df44231a72bfa25a1259c73",
    "rank": 2,
    "region": "cn-north-7",
    "relate_type": "requirement",
    "release_dev": "fd89a8d9dce64c54ade3d7fc9d6cd2dd",
    "release_id": "9374510",
    "remark": "3",
    "result_code": "4sfsd82e",
    "scene_flag": "Debugging Case",
    "service_type": 3,
    "snp_no": "DTS999999AAAA9999",
    "stage": "3",
    "status_code": "4sfsd82e",
    "steps": [
      {
        "expect_result": "\u003cp\u003eExpected results:\u003c/p\u003e",
        "step_actual": "\u003cp\u003eActual results:\u003c/p\u003e",
        "step_result": "\u003cp\u003eStep Results:\u003c/p\u003e",
        "test_step": "\u003cp\u003eStep description:\u003c/p\u003e"
      }
    ],
    "svn_script_path": "ApiTest/Test(API)_Alpha/src/scripts/user/script.java",
    "tags": "aa,bb",
    "test_base_num": "12",
    "test_factor_number": "4sfsd82e",
    "test_feature": "The Market",
    "test_mind_id": "402882e172c12ee60172c1b4642900c99",
    "test_mind_url": "string",
    "test_pattern_number": "402882e",
    "test_step": "1. Click Automatic Test.",
    "test_type": 0,
    "testcase_project": "1",
    "time_cost": 5000,
    "to_be_auto_exec": 0,
    "version_uri": "932opbu6aaf"
  },
  "path": {
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest CreateVersionTestCase --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Resource type
  result.value.author
    string    Created By
  result.value.name
    string    Name
  result.value.rank
    integer    Levels
  result.value.preparation
    string    Preconditions
  result.value.remark
    string    Remarks
  result.value.stage
    string    Test Phase
  result.value.activity
    string    Type of test
  result.value.keywords
    string    Key words
  result.value.market
    string    apitest Mark whether the code has been committed
  result.value.designer
    string    Designers
  result.value.tags
    string    Labels
  result.value.execute_parameter
    string    Execution Parameters
  result.value.region
    string    Logical region
  result.value.owner
    string    Handler ID, which is specified by the IteratorTestCase field.
  result.value.last_modifier
    string    Last Modified By
  result.value.last_modified
    string    Last modification time.
  result.value.last_modified_timestamp
    integer    Modification Time Timestamp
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
    string    Create Version URI
  result.value.creation_date
    string    Creation Time
  result.value.creation_date_timestamp
    integer    Creation Time Timestamp
  result.value.author_name
    string    Creator Name
  result.value.comment
    string    Remarks
  result.value.number
    string    Numbering
  result.value.case_type
    integer    Case Type
  result.value.platform_type
    integer    Execution Platform Type
  result.value.service_type
    integer    Type of service
  result.value.service_type_name
    string    Service Type Name
  result.value.test_type
    integer    Type of test
  result.value.test_type_name
    string    Test Type Name
  result.value.design_note
    string    DESIGN DESCRIPTION
  result.value.test_step
    string    Test Procedure
  result.value.expect_output
    string    Desired outcome
  result.value.env_type
    string    Test Environment Type
  result.value.exe_platform
    string    Execution Platform
  result.value.testcase_project
    string    Test Engineering
  result.value.svn_script_path
    string    Script Path
  result.value.map_restrict
    string    Constraints
  result.value.network_script_name
    string    Network Script Name
  result.value.auto_type
    integer    Automation type. 0, non-automation 1, automation
  result.value.to_be_auto_exec
    integer    be executed automatically
  result.value.last_result
    string    Last Result
  result.value.last_result_uri
    string    Last Result Uri
  result.value.feature_uri
    string    Directory Uri
  result.value.feature_name
    string    Directory name
  result.value.interface_name
    string    Test Interface Name
  result.value.snp_no
    string    Network problem ID
  result.value.dr_relation_id
    string    Associated Requirement No.
  result.value.issue_name
    string    Requirement Name
  result.value.test_base_num
    string    Test Base
  result.value.automatically_executed
    integer    Whether the task is automatically executed
  result.value.first_execute_time
    string    First Execution Time
  result.value.detect_type
    string    Detection Type
  result.value.execute_param
    string    Execution Parameters
  result.value.test_feature
    string    Analysis Domain
  result.value.is_contract_testcase
    integer    Indicates whether a case is a contract case. 0, no; 1, yes.
  result.value.time_cost
    number    Total Duration
  result.value.be_auto_type_time
    string    Record the time when the case type is changed from non-automation to automation.
  result.value.compare_number
    string    Matching Case No.
  result.value.scene_flag
    string    Scenario ID
  result.value.base_flag
    string    Base Flag
  result.value.para_validator
    string    Indicates whether a case is generated from the YAML file. The default value is false.
  result.value.knet_node_id
    string    knet node id
  result.value.last_exe_author
    string    Last Executed By
  result.value.cloud_carrier
    string    Carriers
  result.value.market_place
    string    Application market
  result.value.test_mind_id
    string    Brain map ID.
  result.value.test_mind_url
    string    Brain Map URL
  result.value.commit_url
    string    git commit url
  result.value.test_pattern_number
    string    Test Mode No.
  result.value.test_factor_number
    string    Test Factor Number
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
    string    Module path
  result.value.module_path_name
    string    Module Path Name
  result.value.execute_latest_time
    string    Last Execution Time
  result.value.execute_duration
    string    Execution Duration
  result.value.execute_times
    integer    Execution Times
  result.value.is_keyword
    integer    Key Case
  result.value.release_dev
    string    Test Version
  result.value.new_created
    string    Whether a case is added by the user
  result.value.project_uuid
    string    Project ID
  result.value.creation_version_name
    string    Create a version name and add fields to the original logic marshall.
  result.value.feature_path
    string    Feature path. Fields are added to the original logic marshall.
  result.value.testcase_uri
    string    Entity test case Uri, IteratorTestCase field
  result.value.owner_name
    string    Handler Name
  result.value.iterator_case_uri
    string    Iterator Case Uri, IteratorTestCase field
  result.value.script_link
    string    scriptLink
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
