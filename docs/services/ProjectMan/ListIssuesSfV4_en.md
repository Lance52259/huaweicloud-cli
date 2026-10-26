# ListIssuesSfV4

Work item type ID, which is a pagination parameter and is used to query work items of a project by creation time.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --created_time_interval
    optional    string    query    Time when a work item is created (start time and end time of the query)
  --limit
    optional    integer    query    The minimum number of records on each page is 1 and the maximum number is 100.
  --offset
    optional    integer    query    The offset starts from 0.
  --tracker_id
    optional    integer    query    Type
  --updated_time_interval
    optional    string    query    Time when a work item is updated (start time and end time of the query).
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan ListIssuesSfV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan ListIssuesSfV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "created_time_interval": "value",
    "limit": 1,
    "offset": 1,
    "tracker_id": 1,
    "updated_time_interval": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan ListIssuesSfV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  issues.[N].actual_work_hours
    number    Indicates the actual person-hours.
  issues.[N].assigned_user.user_id
    string    User UUID
  issues.[N].assigned_user.user_num_id
    integer    User Digital ID
  issues.[N].assigned_user.id
    integer    Specifies the user ID.
  issues.[N].assigned_user.name
    string    User Name
  issues.[N].assigned_user.nick_name
    string    Nickname
  issues.[N].author.user_id
    string    User UUID
  issues.[N].author.user_num_id
    integer    User Digital ID
  issues.[N].author.id
    integer    Specifies the user ID.
  issues.[N].author.name
    string    User Name
  issues.[N].author.nick_name
    string    Nickname
  issues.[N].begin_time
    integer    Work Item Start Time
  issues.[N].closed_time
    integer    Time when a work item is closed.
  issues.[N].created_time
    integer    Created
  issues.[N].custom_feilds.[N].key
    string    Customizing Work Item Attributes
  issues.[N].custom_feilds.[N].name
    string    User-defined Work Item Name
  issues.[N].custom_feilds.[N].value
    string    User-defined Work Item Value
  issues.[N].developer.user_id
    string    User UUID
  issues.[N].developer.user_num_id
    integer    User Digital ID
  issues.[N].developer.id
    integer    Specifies the user ID.
  issues.[N].developer.name
    string    User Name
  issues.[N].developer.nick_name
    string    Nickname
  issues.[N].discover_version
    string    Version Where the Problem Is Found
  issues.[N].end_time
    integer    Work Item End Time
  issues.[N].done_ratio
    integer    Work Item Progress Value
  issues.[N].expected_work_hours
    number    Expected
  issues.[N].order
    integer    Order.
  issues.[N].parent_issue_id
    integer    ID of the parent work item.
  issues.[N].release_version
    string    Released Version
  issues.[N].root_issue_id
    integer    ID of the root work item.
  issues.[N].story_point.id
    integer    Story point ID.
  issues.[N].story_point.name
    string    Story Point
  issues.[N].domain.id
    integer    Identifies a domain.
  issues.[N].domain.name
    string    fields
  issues.[N].iteration.id
    integer    Identifies a sprint.
  issues.[N].iteration.name
    string    Iteration Name
  issues.[N].module.id
    integer    Specifies the module ID.
  issues.[N].module.name
    string    Module
  issues.[N].priority.id
    integer    Identifies a priority.
  issues.[N].priority.name
    string    Priority
  issues.[N].severity.id
    integer    Identifies a severity.
  issues.[N].severity.name
    string    Indicates the level of severity.
  issues.[N].status.id
    integer    Status ID.
  issues.[N].status.name
    string    Event Name
  issues.[N].tracker.id
    integer    Type ID
  issues.[N].tracker.name
    string    Object
  issues.[N].subject
    string    Indicates the title of the work item.
  issues.[N].updated_time
    integer    Work Item Update Time
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "issues": [
    {
      "actual_work_hours": 10,
      "assigned_user": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "author": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "begin_time": 1590940800000,
      "closed_time": 1590940800000,
      "created_time": 1590940800000,
      "custom_feilds": [
        {
          "key": "customField15",
          "name": "Single select checkbox",
          "value": "15Demo"
        }
      ],
      "developer": {
        "id": 4091,
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom",
        "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
        "user_num_id": 1223
      },
      "discover_version": "ProjectMan 8.0.0",
      "domain": {
        "id": 14,
        "name": "Performance"
      },
      "done_ratio": 0,
      "end_time": 1590940800000,
      "expected_work_hours": 9,
      "iteration": {
        "id": 456,
        "name": "Iteration 1"
      },
      "module": {
        "id": 456,
        "name": "Project"
      },
      "order": 1,
      "parent_issue_id": 123,
      "priority": {
        "id": 1,
        "name": "Low"
      },
      "release_version": "ProjectMan 8.0.0",
      "root_issue_id": 0,
      "severity": {
        "id": 12,
        "name": "Minor"
      },
      "status": {
        "id": 1,
        "name": "Adding entities or relationships"
      },
      "story_point": {
        "id": 1,
        "name": "0"
      },
      "subject": "Provides an interface for querying work.",
      "tracker": {
        "id": 7,
        "name": "story"
      },
      "updated_time": 1576114296000
    }
  ],
  "total": 1
}
```
### Error response example (HTTP 400)

```json
{
  "error_code": "PM.00000001",
  "error_msg": "Parameter error."
}
```
### Error response example (HTTP 401)

```json
{
  "error_code": "DEV.00000003",
  "error_msg": "The authentication information has expired."
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
