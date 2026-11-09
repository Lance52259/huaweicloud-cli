# ShowIteratorDetail

Queries iteration plan details, including statistics

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `GET /GT3KServer/v4/iterators/{{iterator_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --iterator_id
    required    string    path    Iteration URI
  --project_uuid
    optional    string    query    Project ID
```

## Examples

```bash
hcloud Cloudtest ShowIteratorDetail --cli-profile=profileName --iterator_id=value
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
  result.value.version
    string    Version to be tested
  result.value.owner
    string    Processor ID
  result.value.creator
    string    Creator ID
  result.value.iterations
    string    associated iteration
  result.value.description
    string    Descriptions
  result.value.region
    string    area of
  result.value.last_modifier
    string    Last Modified By
  result.value.last_modified
    string    Last modification time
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
  result.value.is_master
    integer    Whether it is the Master branch
  result.value.is_iterator
    integer    Is Iterative
  result.value.plan_start_date
    string    Start Time
  result.value.plan_end_date
    string    End time
  result.value.service_id
    string    Indicates the microservice ID
  result.value.service_name
    string    Microservice name
  result.value.pbi_id
    string    PBI ID
  result.value.pbi_name
    string    PBI information
  result.value.plan_id
    string    Plan ID
  result.value.metric_pbi_ids
    string    Measure PBI ID
  result.value.metric_pbi_id_names
    string    Measure PBI Name
  result.value.last_syn_date
    string    Last Sync Time
  result.value.is_closed
    string    Whether the version is closed
  result.value.asyn_git
    string    Synchronize Git Repository
  result.value.schema_no
    integer    Schema ID
  result.value.finish_date
    string    Actual Iteration Completion Time
  result.value.owner_name
    string    Processor Name
  result.value.creator_name
    string    Creator Name
  result.value.current_stage
    string    Current Phase
  result.value.service_types
    string    Type of service
  result.value.risk_rating
    integer    Risk Level
  result.value.risk_des
    string    Risk Description
  result.value.project_uuid
    string    Project ID
  result.value.domain_id
    string    Tenant ID
  result.value.pi_id
    string    ID of a PI
  result.value.start_date
    string    Planned Start Time
  result.value.start_date_timestamp
    integer    Schedule Start Time Timestamp
  result.value.end_date
    string    Planned End Time
  result.value.end_date_timestamp
    integer    Schedule End Time Timestamp
  result.value.actual_start_date
    string    Actual Start Time
  result.value.actual_start_date_timestamp
    integer    Actual Start Time Timestamp
  result.value.actual_end_date
    string    Actual Completion Time
  result.value.actual_end_date_timestamp
    integer    Actual Start Time Timestamp
  result.value.is_expired
    string    Overdue or Not
  result.value.expired_info
    string    Expired plan information. If the value is empty, it indicates that the plan is not expired. Otherwise, the specific expired information is provided
  result.value.stages.[N]
    array<string>    Iteration plan, including design, execution, and report by default
  result.value.design.issue_num
    integer    Total number of requirements
  result.value.design.issue_cover_num
    integer    Number of Covered Requirements
  result.value.design.case_num
    integer    Number of cases
  result.value.execute.execute_case_num
    integer    Number of Executed Cases
  result.value.execute.defect_num
    integer    Total number of defects
  result.value.execute.completed_defect_num
    integer    Number of Completed Defects
  result.value.execute.case_success_rate
    string    Test Case Pass Rate
  result.value.execute.case_execution_rate
    string    Test case execution rate
  result.value.report.case_success_rate
    string    Test Case Pass Rate
  result.value.report.case_complete_rate
    string    Test case completion rate
  result.value.branch_uri
    string    Branch URI
  result.value.branch_name
    string    Branch Name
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
