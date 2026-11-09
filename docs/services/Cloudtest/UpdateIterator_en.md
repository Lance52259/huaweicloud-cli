# UpdateIterator

Modify Test Plan

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `PUT /GT3KServer/v4/iterators/{{iterator_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --iterator_id
    required    string    path    Iteration URI
  --name
    required    string    body    Name
  --project_uuid
    required    string    body    Project ID (Microservice ID in the CloudDragon scenario)
  --asyn_git
    optional    string    body    Synchronize Git Repository
  --current_stage
    optional    string    body    Current Phase
  --description
    optional    string    body    Descriptions
  --is_master
    optional    string    body    Whether it is the Master branch
  --is_update_risk
    optional    string    body    Edit Risk Info Tag
  --issue_list.[N].has_child
    optional    boolean    body    Sub-requirement
  --issue_list.[N].is_open
    optional    boolean    body    Whether to Expand
  --issue_list.[N].work_item_id
    optional    string    body    Work Item Number
  --iterations.[N]
    optional    array<string>    body    associated iteration
  --number
    optional    string    body    Development Branch Name
  --owner
    optional    string    body    Processor ID
  --pbi_id
    optional    string    body    PBI ID
  --pbi_name
    optional    string    body    PBI information
  --pi_id
    optional    string    body    ID of pi. The hierarchy is pi -> iteration -> requirement
  --plan_end_date
    optional    string    body    End time
  --plan_end_timestamp
    optional    integer    body    End Timestamp
  --plan_start_date
    optional    string    body    Start Time
  --plan_start_timestamp
    optional    integer    body    Start Timestamp
  --project_name
    optional    string    body    Project Name (In the CloudDragon scenario, set this parameter to the microservice name.)
  --risk_des
    optional    string    body    Risk Description
  --risk_rating
    optional    integer    body    Risk Level
  --service_types.[N]
    optional    array<string>    body    Type of test
  --version
    optional    string    body    Version to be tested
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest UpdateIterator --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest UpdateIterator --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "asyn_git": "0",
    "current_stage": "create",
    "description": "This is the description",
    "is_master": "0",
    "is_update_risk": "1",
    "issue_list": [
      {
        "has_child": false,
        "is_open": false,
        "work_item_id": "2356888"
      }
    ],
    "iterations": [
      {}
    ],
    "name": "Name",
    "number": "Development Branch Name",
    "owner": "efdb403066474ab08836b9eeaaa23bca",
    "pbi_id": "23381614",
    "pbi_name": "{\"pbiName\":\"HUTAF TMSS V600R013C00\",\"pbiPath\":[]}",
    "pi_id": "883309798865547265",
    "plan_end_date": "2021-01-01 00:00:00",
    "plan_end_timestamp": 1660617261016,
    "plan_start_date": "2021-01-01 00:00:00",
    "plan_start_timestamp": 1660617231016,
    "project_name": "CloudTMSSTest",
    "project_uuid": "1f22e3511dd348e38131b4066afbd0b4",
    "risk_des": "Risk Description",
    "risk_rating": 0,
    "service_types": [
      {}
    ],
    "version": "1.0.0"
  },
  "path": {
    "iterator_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest UpdateIterator --cli-profile=profileName --cli-jsonInput=request.json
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
  result.value.version
    string    Version to be tested
  result.value.owner
    string    Owner
  result.value.creator
    string    Creator ID
  result.value.iterations
    string    associative iteration
  result.value.description
    string    Description
  result.value.region
    string    Region
  result.value.last_modifier
    string    Last Modification user
  result.value.last_modified
    string    Last Modification Time
  result.value.last_modified_timestamp
    integer    Last Modification Timestamp
  result.value.last_change_time
    string    Last Change Time
  result.value.version_uri
    string    Version URI
  result.value.origin_uri
    string    Source resource URI
  result.value.parent_uri
    string    Parent resource URI
  result.value.parent_path
    string    Parent resource path
  result.value.creation_version_uri
    string    Creation version URI
  result.value.creation_date
    string    Creation time
  result.value.creation_date_timestamp
    integer    Creation timestamp
  result.value.author_name
    string    author
  result.value.comment
    string    Remark
  result.value.number
    string    Number
  result.value.is_master
    integer    Indicates whether the branch is a master branch.
  result.value.is_iterator
    integer    Indicates whether it is an iteration.
  result.value.plan_start_date
    string    Start Time
  result.value.plan_end_date
    string    End Time
  result.value.service_id
    string    Microservice ID
  result.value.service_name
    string    Microservice Name
  result.value.pbi_id
    string    PBI ID
  result.value.pbi_name
    string    PBI Information(JSON)
  result.value.plan_id
    string    test plan ID
  result.value.metric_pbi_ids
    string    metric PBI ID
  result.value.metric_pbi_id_names
    string    metric PBI names list
  result.value.last_syn_date
    string    Last Synchronization Time
  result.value.is_closed
    string    Indicates whether the version is disabled.
  result.value.asyn_git
    string    Indicates whether to synchronize the Git library.
  result.value.schema_no
    integer    Schema ID
  result.value.finish_date
    string    Actual iteration completion time
  result.value.owner_name
    string    Owner Name
  result.value.creator_name
    string    Creator Name
  result.value.current_stage
    string    Current stage
  result.value.service_types
    string    Service Type
  result.value.risk_rating
    integer    Risk Level
  result.value.risk_des
    string    risk Description
  result.value.project_uuid
    string    Project UUID
  result.value.domain_id
    string    domain ID
  result.value.pi_id
    string    PI ID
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
      "asyn_git": "0",
      "author": "efdb403066474ab08836b9eeaaa23bca",
      "author_name": "tester",
      "comment": "Remarks",
      "creation_date": "string",
      "creation_date_timestamp": 1660617231016,
      "creation_version_uri": "001s16gt68e",
      "creator": "efdb403066474ab08836b9eeaaa23bca",
      "creator_name": "Bob",
      "current_stage": "create",
      "description": "Description",
      "domain_id": "077825a74480d4cc0f4ac01fd3fad800",
      "finish_date": "string",
      "is_closed": "0",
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
      "number": 123,
      "origin_uri": "001rv5i9u14",
      "owner": "efdb403066474ab08836b9eeaaa23bca",
      "owner_name": "xxx",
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
      "risk_des": "There are risks.",
      "risk_rating": 0,
      "schema_no": 12,
      "service_id": "73ad9ecbf32f44928b51a5d2c96720b8",
      "service_name": "CloudTMSSTest",
      "service_types": "[\"0\",\"1\",\"6\"]",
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
