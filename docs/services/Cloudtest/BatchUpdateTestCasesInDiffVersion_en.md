# BatchUpdateTestCasesInDiffVersion

Modifying Test Cases in Different Branches or Iterations in Batches

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `PUT /v4/batch/update/testcases`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --[N].activity
    optional    string    body    Type of test
  --[N].add_to_iterator
    optional    string    body    Add external requirements to the iteration ID.
  --[N].attachments.[N].doc_id
    optional    string    body    Document ID.
  --[N].attachments.[N].file_name
    optional    string    body    Filenames
  --[N].attachments.[N].file_path
    optional    string    body    File Path
  --[N].attachments.[N].file_size
    optional    string    body    File size
  --[N].attachments.[N].file_type
    optional    string    body    Document Type
  --[N].attachments.[N].override
    optional    boolean    body    Whether the attachment is to be overwritten
  --[N].attachments.[N].override_id
    optional    string    body    Duplicate Case ID
  --[N].attachments.[N].related_type
    optional    string    body    Related Type
  --[N].attachments.[N].storage_system
    optional    string    body    Differentiate between file storage systems
  --[N].attachments.[N].store_file_name
    optional    string    body    Save File Name
  --[N].attachments.[N].system_type
    optional    string    body    System Differentiation
  --[N].author
    optional    string    body    Created By
  --[N].auto_type
    optional    integer    body    Automation type. 0, non-automation 1, automation
  --[N].automatically_executed
    optional    integer    body    Whether the task is automatically executed
  --[N].base_flag
    optional    string    body    Scenario ID
  --[N].be_auto_type_time
    optional    string    body    Record the time when the case type is changed from non-automation to automation.
  --[N].case_type
    optional    integer    body    Case Type
  --[N].cloud_carrier
    optional    string    body    Carriers
  --[N].commit_url
    optional    string    body    git commit url
  --[N].compare_number
    optional    string    body    Matching Case No.
  --[N].creation_version_uri
    optional    string    body    Create Version Uri
  --[N].custom_field_1
    optional    string    body    Custom Field 1
  --[N].custom_field_10
    optional    string    body    Custom Field 10
  --[N].custom_field_11
    optional    string    body    Custom Field 11
  --[N].custom_field_12
    optional    string    body    Custom Field 12
  --[N].custom_field_13
    optional    string    body    Custom Field 13
  --[N].custom_field_14
    optional    string    body    Custom Field 14
  --[N].custom_field_15
    optional    string    body    Custom Field 15
  --[N].custom_field_16
    optional    string    body    Custom Field 16
  --[N].custom_field_17
    optional    string    body    Custom Field 17
  --[N].custom_field_18
    optional    string    body    Custom Field 18
  --[N].custom_field_19
    optional    string    body    Custom Field 19
  --[N].custom_field_2
    optional    string    body    Custom Field 2
  --[N].custom_field_20
    optional    string    body    Custom Field 20
  --[N].custom_field_21
    optional    string    body    Custom Field 21
  --[N].custom_field_22
    optional    string    body    Custom Field 22
  --[N].custom_field_23
    optional    string    body    Custom Field 23
  --[N].custom_field_24
    optional    string    body    Custom Field 24
  --[N].custom_field_25
    optional    string    body    Custom Field 25
  --[N].custom_field_3
    optional    string    body    Custom Field 3
  --[N].custom_field_4
    optional    string    body    Custom Field 4
  --[N].custom_field_5
    optional    string    body    Custom Field 5
  --[N].custom_field_6
    optional    string    body    Custom Field 6
  --[N].custom_field_7
    optional    string    body    Custom Field 7
  --[N].custom_field_8
    optional    string    body    Custom Field 8
  --[N].custom_field_9
    optional    string    body    Custom Field 9
  --[N].design_note
    optional    string    body    DESIGN DESCRIPTION
  --[N].designer
    optional    string    body    Designers
  --[N].detect_type
    optional    string    body    Detection Type
  --[N].dr_relation_id
    optional    string    body    Associated Requirement No.
  --[N].env_type
    optional    string    body    Test Environment Type
  --[N].exe_platform
    optional    string    body    Execution Platform
  --[N].execute_duration
    optional    string    body    Execution Duration
  --[N].execute_latest_time
    optional    string    body    Last Execution Time
  --[N].execute_param
    optional    string    body    Execution Parameters
  --[N].execute_parameter
    optional    string    body    Execution Parameters
  --[N].expect_output
    optional    string    body    Desired outcome
  --[N].feature_uri
    optional    string    body    Directory Uri
  --[N].first_execute_time
    optional    string    body    First Execution Time
  --[N].interface_name
    optional    string    body    Test Interface Name
  --[N].is_contract_testcase
    optional    integer    body    Indicates whether a case is a contract case. 0, no; 1, yes.
  --[N].is_keyword
    optional    integer    body    Key Case
  --[N].keywords
    optional    string    body    Key words
  --[N].knet_node_id
    optional    string    body    knet node id
  --[N].label_id
    optional    string    body    Label ID
  --[N].label_names.[N]
    optional    array<string>    body    List of label names during external case operations.
  --[N].last_exe_author
    optional    string    body    Last Executed By
  --[N].last_result
    optional    string    body    Last Result
  --[N].last_result_uri
    optional    string    body    Last Result Uri
  --[N].map_restrict
    optional    string    body    Constraints
  --[N].market
    optional    string    body    apitest Mark whether the code has been committed
  --[N].market_place
    optional    string    body    Application market
  --[N].module_id
    optional    string    body    Module ID
  --[N].name
    optional    string    body    Name
  --[N].need_update_relation
    optional    string    body    Modify Association
  --[N].network_script_name
    optional    string    body    Network Script Name
  --[N].new_created
    optional    integer    body    Whether a case is added by the user
  --[N].number
    optional    string    body    Case No.
  --[N].only_change_script
    optional    string    body    Externally, only the Java script path identifier of the interface case is updated.
  --[N].owner
    optional    string    body    Handler
  --[N].para_validator
    optional    string    body    Indicates whether a case is generated from the YAML file. The default value is false.
  --[N].platform_type
    optional    integer    body    Execution Platform Type
  --[N].preparation
    optional    string    body    Preconditions
  --[N].project_uuid
    optional    string    body    Project ID. The project ID is used externally, and the default value is used internally.
  --[N].rank
    optional    integer    body    Case Level
  --[N].region
    optional    string    body    Logical region. Use the actual region of the public cloud externally and use the default value internally.
  --[N].relate_type
    optional    string    body    External Associated Resource Type
  --[N].release_dev
    optional    string    body    Test Version
  --[N].release_id
    optional    string    body    Iteration ID
  --[N].remark
    optional    string    body    Remarks
  --[N].result_code
    optional    string    body    Result Code
  --[N].scene_flag
    optional    string    body    Scenario ID
  --[N].service_type
    optional    integer    body    Type of service
  --[N].snp_no
    optional    string    body    Network problem ID
  --[N].stage
    optional    string    body    Test Phase
  --[N].status_code
    optional    string    body    Status Code
  --[N].steps.[N].expect_result
    optional    string    body    Expected Result
  --[N].steps.[N].step_actual
    optional    string    body    Actual result of the step
  --[N].steps.[N].step_result
    optional    string    body    Step Results
  --[N].steps.[N].test_step
    optional    string    body    Test Procedure
  --[N].svn_script_path
    optional    string    body    Script Path
  --[N].tags
    optional    string    body    Labels
  --[N].test_base_num
    optional    string    body    Test Base
  --[N].test_factor_number
    optional    string    body    Test Factor Number
  --[N].test_feature
    optional    string    body    Analysis Domain
  --[N].test_mind_id
    optional    string    body    Brain map ID.
  --[N].test_mind_url
    optional    string    body    Brain Map URL
  --[N].test_pattern_number
    optional    string    body    Test Mode No.
  --[N].test_step
    optional    string    body    Test Procedure
  --[N].test_type
    optional    integer    body    Type of test
  --[N].testcase_project
    optional    string    body    Test Engineering
  --[N].time_cost
    optional    number    body    Total Duration
  --[N].to_be_auto_exec
    optional    integer    body    be executed automatically
  --[N].version_uri
    optional    string    body    Branch or iteration URI
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest BatchUpdateTestCasesInDiffVersion --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest BatchUpdateTestCasesInDiffVersion --skeleton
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
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest BatchUpdateTestCasesInDiffVersion --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    ok|failed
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
  result.value.last_modifier
    string    Last Modified By
  result.value.last_modified
    string    Last Modification Time
  result.value.last_modified_timestamp
    integer    Modify the timestamp.
  result.value.last_change_time
    string    Last Change Time
  result.value.version_uri
    string    Version URI
  result.value.origin_uri
    string    Source resource URI
  result.value.parent_uri
    string    Parent Resource URI
  result.value.parent_path
    string    Parent Resource Path
  result.value.creation_version_uri
    string    Create Version URI
  result.value.creation_date
    string    Creation time
  result.value.creation_date_timestamp
    integer    Create Timestamp
  result.value.author_name
    string    Creator Name
  result.value.comment
    string    Remarks
  result.value.number
    string    No.
  result.value.success_list.[N].uri
    string    Resource URI
  result.value.success_list.[N].type
    string    Resource type
  result.value.success_list.[N].author
    string    Created By
  result.value.success_list.[N].name
    string    Name
  result.value.success_list.[N].rank
    integer    Levels
  result.value.success_list.[N].preparation
    string    Preconditions
  result.value.success_list.[N].remark
    string    Remarks
  result.value.success_list.[N].stage
    string    Test Phase
  result.value.success_list.[N].activity
    string    Type of test
  result.value.success_list.[N].keywords
    string    Key words
  result.value.success_list.[N].market
    string    apitest Mark whether the code has been committed
  result.value.success_list.[N].designer
    string    Designers
  result.value.success_list.[N].tags
    string    Labels
  result.value.success_list.[N].execute_parameter
    string    Execution Parameters
  result.value.success_list.[N].region
    string    Logical region
  result.value.success_list.[N].owner
    string    Handler ID, which is specified by the IteratorTestCase field.
  result.value.success_list.[N].last_modifier
    string    Last Modified By
  result.value.success_list.[N].last_modified
    string    Last modification time.
  result.value.success_list.[N].last_modified_timestamp
    integer    Modification Time Timestamp
  result.value.success_list.[N].last_change_time
    string    Last Change Time
  result.value.success_list.[N].version_uri
    string    Version URI
  result.value.success_list.[N].origin_uri
    string    Source Resource URI
  result.value.success_list.[N].parent_uri
    string    Parent Resource URI
  result.value.success_list.[N].parent_path
    string    Parent Resource Path
  result.value.success_list.[N].creation_version_uri
    string    Create Version URI
  result.value.success_list.[N].creation_date
    string    Creation Time
  result.value.success_list.[N].creation_date_timestamp
    integer    Creation Time Timestamp
  result.value.success_list.[N].author_name
    string    Creator Name
  result.value.success_list.[N].comment
    string    Remarks
  result.value.success_list.[N].number
    string    Numbering
  result.value.success_list.[N].case_type
    integer    Case Type
  result.value.success_list.[N].platform_type
    integer    Execution Platform Type
  result.value.success_list.[N].service_type
    integer    Type of service
  result.value.success_list.[N].service_type_name
    string    Service Type Name
  result.value.success_list.[N].test_type
    integer    Type of test
  result.value.success_list.[N].test_type_name
    string    Test Type Name
  result.value.success_list.[N].design_note
    string    DESIGN DESCRIPTION
  result.value.success_list.[N].test_step
    string    Test Procedure
  result.value.success_list.[N].expect_output
    string    Desired outcome
  result.value.success_list.[N].env_type
    string    Test Environment Type
  result.value.success_list.[N].exe_platform
    string    Execution Platform
  result.value.success_list.[N].testcase_project
    string    Test Engineering
  result.value.success_list.[N].svn_script_path
    string    Script Path
  result.value.success_list.[N].map_restrict
    string    Constraints
  result.value.success_list.[N].network_script_name
    string    Network Script Name
  result.value.success_list.[N].auto_type
    integer    Automation type. 0, non-automation 1, automation
  result.value.success_list.[N].to_be_auto_exec
    integer    be executed automatically
  result.value.success_list.[N].last_result
    string    Last Result
  result.value.success_list.[N].last_result_uri
    string    Last Result Uri
  result.value.success_list.[N].feature_uri
    string    Directory Uri
  result.value.success_list.[N].feature_name
    string    Directory name
  result.value.success_list.[N].interface_name
    string    Test Interface Name
  result.value.success_list.[N].snp_no
    string    Network problem ID
  result.value.success_list.[N].dr_relation_id
    string    Associated Requirement No.
  result.value.success_list.[N].issue_name
    string    Requirement Name
  result.value.success_list.[N].test_base_num
    string    Test Base
  result.value.success_list.[N].automatically_executed
    integer    Whether the task is automatically executed
  result.value.success_list.[N].first_execute_time
    string    First Execution Time
  result.value.success_list.[N].detect_type
    string    Detection Type
  result.value.success_list.[N].execute_param
    string    Execution Parameters
  result.value.success_list.[N].test_feature
    string    Analysis Domain
  result.value.success_list.[N].is_contract_testcase
    integer    Indicates whether a case is a contract case. 0, no; 1, yes.
  result.value.success_list.[N].time_cost
    number    Total Duration
  result.value.success_list.[N].be_auto_type_time
    string    Record the time when the case type is changed from non-automation to automation.
  result.value.success_list.[N].compare_number
    string    Matching Case No.
  result.value.success_list.[N].scene_flag
    string    Scenario ID
  result.value.success_list.[N].base_flag
    string    Base Flag
  result.value.success_list.[N].para_validator
    string    Indicates whether a case is generated from the YAML file. The default value is false.
  result.value.success_list.[N].knet_node_id
    string    knet node id
  result.value.success_list.[N].last_exe_author
    string    Last Executed By
  result.value.success_list.[N].cloud_carrier
    string    Carriers
  result.value.success_list.[N].market_place
    string    Application market
  result.value.success_list.[N].test_mind_id
    string    Brain map ID.
  result.value.success_list.[N].test_mind_url
    string    Brain Map URL
  result.value.success_list.[N].commit_url
    string    git commit url
  result.value.success_list.[N].test_pattern_number
    string    Test Mode No.
  result.value.success_list.[N].test_factor_number
    string    Test Factor Number
  result.value.success_list.[N].status_code
    string    Status Code
  result.value.success_list.[N].result_code
    string    Result Code
  result.value.success_list.[N].release_id
    string    Iteration ID
  result.value.success_list.[N].label_id
    string    Label ID
  result.value.success_list.[N].labels.[N].uri
    string    uri
  result.value.success_list.[N].labels.[N].region
    string    region id
  result.value.success_list.[N].labels.[N].label_name
    string    label name
  result.value.success_list.[N].labels.[N].service_type
    string    Service type
  result.value.success_list.[N].labels.[N].resource_type
    string    Resource type (TestCase, case; Task, test suite)
  result.value.success_list.[N].labels.[N].project_id
    string    Project ID
  result.value.success_list.[N].module_id
    string    Module ID
  result.value.success_list.[N].module_name
    string    Module Name
  result.value.success_list.[N].module_path
    string    Module path
  result.value.success_list.[N].module_path_name
    string    Module Path Name
  result.value.success_list.[N].execute_latest_time
    string    Last Execution Time
  result.value.success_list.[N].execute_duration
    string    Execution Duration
  result.value.success_list.[N].execute_times
    integer    Execution Times
  result.value.success_list.[N].is_keyword
    integer    Key Case
  result.value.success_list.[N].release_dev
    string    Test Version
  result.value.success_list.[N].new_created
    string    Whether a case is added by the user
  result.value.success_list.[N].project_uuid
    string    Project ID
  result.value.success_list.[N].creation_version_name
    string    Create a version name and add fields to the original logic marshall.
  result.value.success_list.[N].feature_path
    string    Feature path. Fields are added to the original logic marshall.
  result.value.success_list.[N].testcase_uri
    string    Entity test case Uri, IteratorTestCase field
  result.value.success_list.[N].owner_name
    string    Handler Name
  result.value.success_list.[N].iterator_case_uri
    string    Iterator Case Uri, IteratorTestCase field
  result.value.success_list.[N].script_link
    string    scriptLink
  result.value.success_list.[N].custom_field_1
    string    Custom Field 1
  result.value.success_list.[N].custom_field_2
    string    Custom Field 2
  result.value.success_list.[N].custom_field_3
    string    Custom Field 3
  result.value.success_list.[N].custom_field_4
    string    Custom Field 4
  result.value.success_list.[N].custom_field_5
    string    Custom Field 5
  result.value.success_list.[N].custom_field_6
    string    Custom Field 6
  result.value.success_list.[N].custom_field_7
    string    Custom Field 7
  result.value.success_list.[N].custom_field_8
    string    Custom Field 8
  result.value.success_list.[N].custom_field_9
    string    Custom Field 9
  result.value.success_list.[N].custom_field_10
    string    Custom Field 10
  result.value.success_list.[N].custom_field_11
    string    Custom Field 11
  result.value.success_list.[N].custom_field_12
    string    Custom Field 12
  result.value.success_list.[N].custom_field_13
    string    Custom Field 13
  result.value.success_list.[N].custom_field_14
    string    Custom Field 14
  result.value.success_list.[N].custom_field_15
    string    Custom Field 15
  result.value.success_list.[N].custom_field_16
    string    Custom Field 16
  result.value.success_list.[N].custom_field_17
    string    Custom Field 17
  result.value.success_list.[N].custom_field_18
    string    Custom Field 18
  result.value.success_list.[N].custom_field_19
    string    Custom Field 19
  result.value.success_list.[N].custom_field_20
    string    Custom Field 20
  result.value.success_list.[N].custom_field_21
    string    Custom Field 21
  result.value.success_list.[N].custom_field_22
    string    Custom Field 22
  result.value.success_list.[N].custom_field_23
    string    Custom Field 23
  result.value.success_list.[N].custom_field_24
    string    Custom Field 24
  result.value.success_list.[N].custom_field_25
    string    Custom Field 25
  result.value.failed_list.[N].steps.[N].test_step
    string    Test Procedure
  result.value.failed_list.[N].steps.[N].expect_result
    string    Expected Result
  result.value.failed_list.[N].steps.[N].step_actual
    string    Actual result of the step
  result.value.failed_list.[N].steps.[N].step_result
    string    Step Results
  result.value.failed_list.[N].attachments.[N].override
    boolean    Whether the attachment is to be overwritten
  result.value.failed_list.[N].attachments.[N].doc_id
    string    Document ID.
  result.value.failed_list.[N].attachments.[N].file_name
    string    Filenames
  result.value.failed_list.[N].attachments.[N].file_path
    string    File Path
  result.value.failed_list.[N].attachments.[N].file_type
    string    Document Type
  result.value.failed_list.[N].attachments.[N].file_size
    string    File size
  result.value.failed_list.[N].attachments.[N].override_id
    string    Duplicate Case ID
  result.value.failed_list.[N].attachments.[N].related_type
    string    Related Type
  result.value.failed_list.[N].attachments.[N].store_file_name
    string    Save File Name
  result.value.failed_list.[N].attachments.[N].system_type
    string    System Differentiation
  result.value.failed_list.[N].attachments.[N].storage_system
    string    Differentiate between file storage systems
  result.value.failed_list.[N].author
    string    Created By
  result.value.failed_list.[N].name
    string    Name
  result.value.failed_list.[N].rank
    integer    Case Level
  result.value.failed_list.[N].owner
    string    Handler
  result.value.failed_list.[N].preparation
    string    Preconditions
  result.value.failed_list.[N].remark
    string    Remarks
  result.value.failed_list.[N].stage
    string    Test Phase
  result.value.failed_list.[N].activity
    string    Type of test
  result.value.failed_list.[N].keywords
    string    Key words
  result.value.failed_list.[N].market
    string    apitest Mark whether the code has been committed
  result.value.failed_list.[N].designer
    string    Designers
  result.value.failed_list.[N].tags
    string    Labels
  result.value.failed_list.[N].region
    string    Logical region. Use the actual region of the public cloud externally and use the default value internally.
  result.value.failed_list.[N].relate_type
    string    External Associated Resource Type
  result.value.failed_list.[N].service_type
    integer    Type of service
  result.value.failed_list.[N].only_change_script
    string    Externally, only the Java script path identifier of the interface case is updated.
  result.value.failed_list.[N].add_to_iterator
    string    Add external requirements to the iteration ID.
  result.value.failed_list.[N].need_update_relation
    string    Modify Association
  result.value.failed_list.[N].creation_version_uri
    string    Create Version Uri
  result.value.failed_list.[N].number
    string    Case No.
  result.value.failed_list.[N].case_type
    integer    Case Type
  result.value.failed_list.[N].platform_type
    integer    Execution Platform Type
  result.value.failed_list.[N].test_type
    integer    Type of test
  result.value.failed_list.[N].design_note
    string    DESIGN DESCRIPTION
  result.value.failed_list.[N].test_step
    string    Test Procedure
  result.value.failed_list.[N].expect_output
    string    Desired outcome
  result.value.failed_list.[N].env_type
    string    Test Environment Type
  result.value.failed_list.[N].exe_platform
    string    Execution Platform
  result.value.failed_list.[N].testcase_project
    string    Test Engineering
  result.value.failed_list.[N].svn_script_path
    string    Script Path
  result.value.failed_list.[N].map_restrict
    string    Constraints
  result.value.failed_list.[N].network_script_name
    string    Network Script Name
  result.value.failed_list.[N].auto_type
    integer    Automation type. 0, non-automation 1, automation
  result.value.failed_list.[N].to_be_auto_exec
    integer    be executed automatically
  result.value.failed_list.[N].last_result
    string    Last Result
  result.value.failed_list.[N].last_result_uri
    string    Last Result Uri
  result.value.failed_list.[N].feature_uri
    string    Directory Uri
  result.value.failed_list.[N].interface_name
    string    Test Interface Name
  result.value.failed_list.[N].snp_no
    string    Network problem ID
  result.value.failed_list.[N].dr_relation_id
    string    Associated Requirement No.
  result.value.failed_list.[N].test_base_num
    string    Test Base
  result.value.failed_list.[N].automatically_executed
    integer    Whether the task is automatically executed
  result.value.failed_list.[N].first_execute_time
    string    First Execution Time
  result.value.failed_list.[N].detect_type
    string    Detection Type
  result.value.failed_list.[N].execute_param
    string    Execution Parameters
  result.value.failed_list.[N].test_feature
    string    Analysis Domain
  result.value.failed_list.[N].is_contract_testcase
    integer    Indicates whether a case is a contract case. 0, no; 1, yes.
  result.value.failed_list.[N].time_cost
    number    Total Duration
  result.value.failed_list.[N].custom_field_1
    string    Custom Field 1
  result.value.failed_list.[N].custom_field_2
    string    Custom Field 2
  result.value.failed_list.[N].custom_field_3
    string    Custom Field 3
  result.value.failed_list.[N].custom_field_4
    string    Custom Field 4
  result.value.failed_list.[N].custom_field_5
    string    Custom Field 5
  result.value.failed_list.[N].custom_field_6
    string    Custom Field 6
  result.value.failed_list.[N].custom_field_7
    string    Custom Field 7
  result.value.failed_list.[N].custom_field_8
    string    Custom Field 8
  result.value.failed_list.[N].custom_field_9
    string    Custom Field 9
  result.value.failed_list.[N].custom_field_10
    string    Custom Field 10
  result.value.failed_list.[N].custom_field_11
    string    Custom Field 11
  result.value.failed_list.[N].custom_field_12
    string    Custom Field 12
  result.value.failed_list.[N].custom_field_13
    string    Custom Field 13
  result.value.failed_list.[N].custom_field_14
    string    Custom Field 14
  result.value.failed_list.[N].custom_field_15
    string    Custom Field 15
  result.value.failed_list.[N].custom_field_16
    string    Custom Field 16
  result.value.failed_list.[N].custom_field_17
    string    Custom Field 17
  result.value.failed_list.[N].custom_field_18
    string    Custom Field 18
  result.value.failed_list.[N].custom_field_19
    string    Custom Field 19
  result.value.failed_list.[N].custom_field_20
    string    Custom Field 20
  result.value.failed_list.[N].custom_field_21
    string    Custom Field 21
  result.value.failed_list.[N].custom_field_22
    string    Custom Field 22
  result.value.failed_list.[N].custom_field_23
    string    Custom Field 23
  result.value.failed_list.[N].custom_field_24
    string    Custom Field 24
  result.value.failed_list.[N].custom_field_25
    string    Custom Field 25
  result.value.failed_list.[N].be_auto_type_time
    string    Record the time when the case type is changed from non-automation to automation.
  result.value.failed_list.[N].compare_number
    string    Matching Case No.
  result.value.failed_list.[N].scene_flag
    string    Scenario ID
  result.value.failed_list.[N].base_flag
    string    Scenario ID
  result.value.failed_list.[N].para_validator
    string    Indicates whether a case is generated from the YAML file. The default value is false.
  result.value.failed_list.[N].knet_node_id
    string    knet node id
  result.value.failed_list.[N].last_exe_author
    string    Last Executed By
  result.value.failed_list.[N].cloud_carrier
    string    Carriers
  result.value.failed_list.[N].market_place
    string    Application market
  result.value.failed_list.[N].test_mind_id
    string    Brain map ID.
  result.value.failed_list.[N].test_mind_url
    string    Brain Map URL
  result.value.failed_list.[N].commit_url
    string    git commit url
  result.value.failed_list.[N].test_pattern_number
    string    Test Mode No.
  result.value.failed_list.[N].test_factor_number
    string    Test Factor Number
  result.value.failed_list.[N].status_code
    string    Status Code
  result.value.failed_list.[N].result_code
    string    Result Code
  result.value.failed_list.[N].release_id
    string    Iteration ID
  result.value.failed_list.[N].label_id
    string    Label ID
  result.value.failed_list.[N].label_names.[N]
    array<string>    List of label names during external case operations.
  result.value.failed_list.[N].module_id
    string    Module ID
  result.value.failed_list.[N].execute_latest_time
    string    Last Execution Time
  result.value.failed_list.[N].execute_duration
    string    Execution Duration
  result.value.failed_list.[N].is_keyword
    integer    Key Case
  result.value.failed_list.[N].release_dev
    string    Test Version
  result.value.failed_list.[N].new_created
    integer    Whether a case is added by the user
  result.value.failed_list.[N].execute_parameter
    string    Execution Parameters
  result.value.failed_list.[N].project_uuid
    string    Project ID. The project ID is used externally, and the default value is used internally.
  result.value.failed_list.[N].version_uri
    string    Branch or iteration URI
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
      "author": "efdb403066474ab08836b9eeaaa23bca",
      "author_name": "tester",
      "comment": "Remarks",
      "creation_date": "string",
      "creation_date_timestamp": 1660617231016,
      "creation_version_uri": "001s16gt68e",
      "failed_list": [],
      "last_change_time": "string",
      "last_modified": "string",
      "last_modified_timestamp": 1660617231016,
      "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
      "name": "Name",
      "number": "No",
      "origin_uri": "001rv5i9u14",
      "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
      "parent_uri": "001s16gt68e",
      "rank": 1,
      "success_list": [],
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
