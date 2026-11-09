# ListIteratorsInfo

Queries the iteration plan list, including statistics, forcibly verify the version.

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/iterators/info/batch-query`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_uuid
    required    string    body    Project ID
  --branch_uri
    optional    string    body    Branch URI
  --current_stage
    optional    string    body    Node of the iteration plan
  --filter.pi_sprints.[N].pi_id
    optional    string    body    PI ID，Hierarchical relationship：pi -> iteration -> requirement
  --filter.pi_sprints.[N].sprints.[N]
    optional    array<string>    body    Iteration List
  --filter.plan_end_date_end
    optional    string    body    Planned End Time Filtering End Time
  --filter.plan_end_date_start
    optional    string    body    Filtering Start Time Point Between Planned Ends
  --iterator_uri
    optional    string    body    Iteration Plan URI
  --name
    optional    string    body    Iteration Plan Name (Fuzzy Search Supported)
  --own
    optional    boolean    body    Is it mine
  --owner_ids.[N]
    optional    array<string>    body    Iteration plan owner set
  --page_no
    optional    integer    body    Current Page
  --page_size
    optional    integer    body    Number of records on each page
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListIteratorsInfo --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListIteratorsInfo --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "branch_uri": "001rv71i97c",
    "current_stage": "create",
    "filter": {
      "pi_sprints": [
        {
          "pi_id": "883309798865547265",
          "sprints": [
            {}
          ]
        }
      ],
      "plan_end_date_end": "string",
      "plan_end_date_start": "string"
    },
    "iterator_uri": "001rvn0bmn81",
    "name": "Test Plan 1",
    "own": true,
    "owner_ids": [
      {}
    ],
    "page_no": 1,
    "page_size": 10,
    "project_uuid": "2d2efdc18027483fa9dc2e1a17e694d5"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListIteratorsInfo --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.total
    integer    If the number of start records is greater than the total number of records, the value is 0. This parameter is valid only for pagination requests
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
  result.value.[N].version
    string    Version to be tested
  result.value.[N].owner
    string    Processor ID
  result.value.[N].creator
    string    Creator ID
  result.value.[N].iterations
    string    associated iteration
  result.value.[N].description
    string    Descriptions
  result.value.[N].region
    string    area of
  result.value.[N].last_modifier
    string    Last Modified By
  result.value.[N].last_modified
    string    Last modification time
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
  result.value.[N].is_master
    integer    Whether it is the Master branch
  result.value.[N].is_iterator
    integer    Is Iterative
  result.value.[N].plan_start_date
    string    Start Time
  result.value.[N].plan_end_date
    string    End time
  result.value.[N].service_id
    string    Indicates the microservice ID
  result.value.[N].service_name
    string    Microservice name
  result.value.[N].pbi_id
    string    PBI ID
  result.value.[N].pbi_name
    string    PBI information
  result.value.[N].plan_id
    string    Plan ID
  result.value.[N].metric_pbi_ids
    string    Measure PBI ID
  result.value.[N].metric_pbi_id_names
    string    Measure PBI Name
  result.value.[N].last_syn_date
    string    Last Sync Time
  result.value.[N].is_closed
    string    Whether the version is closed
  result.value.[N].asyn_git
    string    Synchronize Git Repository
  result.value.[N].schema_no
    integer    Schema ID
  result.value.[N].finish_date
    string    Actual Iteration Completion Time
  result.value.[N].owner_name
    string    Processor Name
  result.value.[N].creator_name
    string    Creator Name
  result.value.[N].current_stage
    string    Current Phase
  result.value.[N].service_types
    string    Type of service
  result.value.[N].risk_rating
    integer    Risk Level
  result.value.[N].risk_des
    string    Risk Description
  result.value.[N].project_uuid
    string    Project ID
  result.value.[N].domain_id
    string    Tenant ID
  result.value.[N].pi_id
    string    ID of a PI
  result.value.[N].start_date
    string    Planned Start Time
  result.value.[N].start_date_timestamp
    integer    Schedule Start Time Timestamp
  result.value.[N].end_date
    string    Planned End Time
  result.value.[N].end_date_timestamp
    integer    Schedule End Time Timestamp
  result.value.[N].actual_start_date
    string    Actual Start Time
  result.value.[N].actual_start_date_timestamp
    integer    Actual Start Time Timestamp
  result.value.[N].actual_end_date
    string    Actual Completion Time
  result.value.[N].actual_end_date_timestamp
    integer    Actual Start Time Timestamp
  result.value.[N].is_expired
    string    Overdue or Not
  result.value.[N].expired_info
    string    Expired plan information. If the value is empty, it indicates that the plan is not expired. Otherwise, the specific expired information is provided
  result.value.[N].stages.[N]
    array<string>    Iteration plan, including design, execution, and report by default
  result.value.[N].design.issue_num
    integer    Total number of requirements
  result.value.[N].design.issue_cover_num
    integer    Number of Covered Requirements
  result.value.[N].design.case_num
    integer    Number of cases
  result.value.[N].execute.execute_case_num
    integer    Number of Executed Cases
  result.value.[N].execute.defect_num
    integer    Total number of defects
  result.value.[N].execute.completed_defect_num
    integer    Number of Completed Defects
  result.value.[N].execute.case_success_rate
    string    Test Case Pass Rate
  result.value.[N].execute.case_execution_rate
    string    Test case execution rate
  result.value.[N].report.case_success_rate
    string    Test Case Pass Rate
  result.value.[N].report.case_complete_rate
    string    Test case completion rate
  result.value.[N].branch_uri
    string    Branch URI
  result.value.[N].branch_name
    string    Branch Name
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
    "value": [
      {
        "actual_end_date": "2021-01-01",
        "actual_end_date_timestamp": 1660617231016,
        "actual_start_date": "2021-01-01",
        "actual_start_date_timestamp": 1660617231016,
        "asyn_git": "0",
        "author": "efdb403066474ab08836b9eeaaa23bca",
        "author_name": "tester",
        "branch_name": "baselines",
        "branch_uri": "005t6ntjble",
        "comment": "Remarks",
        "creation_date": "string",
        "creation_date_timestamp": 1660617231016,
        "creation_version_uri": "001s16gt68e",
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "creator_name": "zhang shan",
        "current_stage": "create",
        "description": "This is the description",
        "design": {
          "case_num": 100,
          "issue_cover_num": 100,
          "issue_num": 100
        },
        "domain_id": "077825a74480d4cc0f4ac01fd3fad800",
        "end_date": "2021-01-01",
        "end_date_timestamp": 1660617231016,
        "execute": {
          "case_execution_rate": "100.0%",
          "case_success_rate": "100.0%",
          "completed_defect_num": 100,
          "defect_num": 100,
          "execute_case_num": 100
        },
        "expired_info": "Overdue for 99 days",
        "finish_date": "string",
        "is_closed": "0",
        "is_expired": "0",
        "is_iterator": 0,
        "is_master": 0,
        "iterations": "[\"12574997\"]",
        "last_change_time": "string",
        "last_modified": "string",
        "last_modified_timestamp": 1660617231016,
        "last_modifier": "efdb403066474ab08836b9eeaaa23bca",
        "last_syn_date": "string",
        "metric_pbi_id_names": "[{\"pbiName\":{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[{\"catagary\":\"402-00024751\",\"id\":\"23381614\"}]},\"pbiId\":\"23381614\"}]",
        "metric_pbi_ids": "7075714;",
        "name": "Name",
        "number": "Numbering",
        "origin_uri": "001rv5i9u14",
        "owner": "efdb403066474ab08836b9eeaaa23bca",
        "owner_name": "Processor Name",
        "parent_path": "/b6c4288728234a2e804b6df9465d7b5b/001s16gt68e",
        "parent_uri": "001s16gt68e",
        "pbi_id": "23381614",
        "pbi_name": "{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[]}",
        "pi_id": "1",
        "plan_end_date": "string",
        "plan_id": "16086987a0274cf98acd255c3029d589",
        "plan_start_date": "string",
        "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
        "rank": 1,
        "region": "cn-north-7",
        "report": {
          "case_complete_rate": "100.0%",
          "case_success_rate": "100.0%"
        },
        "risk_des": "There is a risk",
        "risk_rating": 0,
        "schema_no": 12,
        "service_id": "73ad9ecbf32f44928b51a5d2c96720b8",
        "service_name": "CloudTMSSTest",
        "service_types": "[\"0\",\"1\",\"6\"]",
        "stages": [
          "design",
          "execute",
          "report"
        ],
        "start_date": "2021-01-01",
        "start_date_timestamp": 1660617231016,
        "type": "TestVersion",
        "uri": "001s16gt6q5",
        "version": "1.0.0",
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
