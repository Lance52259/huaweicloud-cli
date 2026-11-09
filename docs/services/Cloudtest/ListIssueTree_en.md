# ListIssueTree

Querying the requirement tree

- Service: Cloudtest (Cloudtest)
- API Version: v1
- Request: `POST /GT3KServer/v4/{{project_id}}/versions/{{version_id}}/issue-tree`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --version_id
    required    string    path    version uri
  --filter.iteration_ids.[N]
    optional    array<string>    body    Iteration ID list.
  --filter.module_id
    optional    string    body    Module ID
  --filter.pi_sprints.[N].pi_id
    optional    string    body    PI ID，Hierarchical relationship：pi -> iteration -> requirement
  --filter.pi_sprints.[N].sprints.[N]
    optional    array<string>    body    Iteration List
  --filter.status_id
    optional    string    body    Requirement status ID
  --filter.subject
    optional    string    body    Requirement name
  --include_sub_issue
    optional    boolean    body    Indicates whether to count the number of sub-requirements. The default value is true.
  --module_id
    optional    string    body    Module ID.
  --page_number
    optional    integer    body    Page Number
  --page_size
    optional    integer    body    Number per page
  --parent_id
    optional    string    body    Parent node ID.
  --service_type
    optional    integer    body    Service type
  --service_types.[N]
    optional    array<integer>    body    Service type set
  --task_uri
    optional    string    body    Task udi
  --tracker_id
    optional    string    body    trackerId
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Cloudtest ListIssueTree --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Cloudtest ListIssueTree --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "filter": {
      "iteration_ids": [
        {}
      ],
      "module_id": "84379534,4387123,4506456",
      "pi_sprints": [
        {
          "pi_id": "883309798865547265",
          "sprints": [
            {}
          ]
        }
      ],
      "status_id": "2,3",
      "subject": "13"
    },
    "include_sub_issue": false,
    "module_id": "1233",
    "page_number": 1,
    "page_size": 10,
    "parent_id": "12345",
    "service_type": 1,
    "service_types": [
      {}
    ],
    "task_uri": "12313",
    "tracker_id": "5,6,7"
  },
  "path": {
    "project_id": "value",
    "version_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Cloudtest ListIssueTree --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  status
    string    External, success|error; internal, ok|failed
  result.value.[N].name
    string    Work Item Name
  result.value.[N].owner
    string    Owner
  result.value.[N].path
    string    Work Item Path
  result.value.[N].start_date
    string    Expected Start Date
  result.value.[N].due_date
    string    Expected End Date
  result.value.[N].region
    string    Logical region. Externally, use the actual region of the public cloud. Internally, use the default value.
  result.value.[N].creator
    string    Creator
  result.value.[N].updator
    string    Updated by
  result.value.[N].project_uuid
    string    Project UUID
  result.value.[N].work_item_id
    string    Work Item Number
  result.value.[N].status_id
    string    Status ID
  result.value.[N].status_name
    string    Status
  result.value.[N].tracker_id
    string    Type ID
  result.value.[N].tracker_name
    string    Type
  result.value.[N].iteration_id
    string    Iteration ID
  result.value.[N].module_id
    string    Module ID
  result.value.[N].severity_id
    string    Importance ID
  result.value.[N].severity_name
    string    Severity
  result.value.[N].parent_workitem_id
    string    Parent work item ID
  result.value.[N].board_id
    string    Dashboard ID
  result.value.[N].board_name
    string    Dashboard
  result.value.[N].create_time
    string    Creation Time
  result.value.[N].update_time
    string    Update Time
  result.value.[N].iteration_name
    string    Iteration Name
  result.value.[N].module_name
    string    Module Name
  result.value.[N].module_path
    string    Module path
  result.value.[N].module_path_name
    string    Module path name
  result.value.[N].owner_name
    string    owner name
  result.value.[N].have_child_dynamic
    boolean    Whether a child work item under the parent work item contains a dynamic
  result.value.[N].has_child
    boolean    Check whether the parent work item has child work items.
  result.value.[N].issue_dynamic_count
    integer    Demand Dynamic Quantity
  result.value.[N].case_count
    integer    Number of test cases
  result.value.[N].sequence_id
    string    xBoard Project Work Item Serial Number
  result.value.[N].pi_id
    string    PI ID，Hierarchical relationship：PI -> iteration -> requirement
  result.value.[N].pi_name
    string    Iteration ID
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
    "value": [
      {
        "board_id": "ad0394a7a27842c281a345ec5d2a8f2c",
        "board_name": "requirement",
        "case_count": 10,
        "create_time": "string",
        "creator": "efdb403066474ab08836b9eeaaa23bca",
        "due_date": "2020-12-15",
        "has_child": true,
        "have_child_dynamic": true,
        "issue_dynamic_count": 12,
        "iteration_id": "12233037",
        "iteration_name": "Iteration 1",
        "module_id": "167561",
        "module_name": "Module 1",
        "module_path": "id1/id2",
        "module_path_name": "Module 1/Module 2",
        "name": "The Find Product function button is invalid.",
        "owner": "e8ad9e7478c94f4eaf90d5a379af9cb1",
        "owner_name": "Tester",
        "parent_workitem_id": "1279405",
        "path": "1279401,1279405,1279421",
        "pi_id": "883309798865547265",
        "pi_name": "12233037",
        "project_uuid": "73ad9ecbf32f44928b51a5d2c96720b8",
        "region": "cn-north-7",
        "sequence_id": "5875482",
        "severity_id": "12",
        "severity_name": "Major",
        "start_date": "2020-11-30",
        "status_id": "1",
        "status_name": "Newly created",
        "tracker_id": "7",
        "tracker_name": "Story",
        "update_time": "string",
        "updator": "3c3bb8f0fab340489cc4563ded7ef63c",
        "work_item_id": "2356888"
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
