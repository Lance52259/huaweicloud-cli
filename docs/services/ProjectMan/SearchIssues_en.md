# SearchIssues

Queries my work items based on filter criteria.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/issues`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --author_id
    optional    string    body    ID of the work item creator.
  --closed_on
    optional    string    body    Work Item End Time Range
  --created_on
    optional    string    body    Work Item Creation Time Range
  --developer_id
    optional    string    body    Work Item Developer ID
  --due_date
    optional    string    body    Work Item Expected End Date Interval
  --limit
    optional    integer    body    Number of records on each page.
  --offset
    optional    integer    body    Specifies the paging index and offset. offset is an integer multiple of limit. limit=10,offset=0,10,20...
  --priority_id
    optional    string    body    Work item priority ID.
  --start_date
    optional    string    body    Work Item Expected Start Date Interval
  --status_id
    optional    string    body    Work Item Status
  --subject
    optional    string    body    Search keyword content
  --tracker_id
    optional    string    body    Work Item Type Id
  --updated_on
    optional    string    body    Work Item Update Time Interval
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan SearchIssues --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan SearchIssues --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "author_id": "4079,4090",
    "closed_on": "1680278400000,1682783999000",
    "created_on": "1680278400000,1682783999000",
    "developer_id": "4079,4090",
    "due_date": "1680278400000,1682956799000",
    "limit": 10,
    "offset": 10,
    "priority_id": "2,3",
    "start_date": "1680278400000,1682006399000",
    "status_id": "5",
    "subject": "test",
    "tracker_id": "5,6,7,3,2",
    "updated_on": "1680278400000,1682783999000"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan SearchIssues --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  issue_list.[N].id
    integer    Work item ID.
  issue_list.[N].subject
    string    Indicates the title of the work item.
  issue_list.[N].parent_issue_id
    integer    Parent work item ID.
  issue_list.[N].parent_issue.id
    integer    Parent work item ID.
  issue_list.[N].parent_issue.subject
    string    Indicates the title of the parent work item.
  issue_list.[N].project.id
    integer    Project ID
  issue_list.[N].project.identifier
    string    Specifies the 32-bit ID of the devcloud project.
  issue_list.[N].project.name
    string    Project Name
  issue_list.[N].project.type
    string    Project Type
  issue_list.[N].release_dev
    string    Released Version
  issue_list.[N].find_release_dev
    string    Actual Released Version
  issue_list.[N].done_ratio
    integer    Completion Rate
  issue_list.[N].expected_work_hours
    number    Indicates the expected person-hours.
  issue_list.[N].actual_work_hours
    number    Indicates the actual person-hours.
  issue_list.[N].tracker.id
    integer    Type Id
  issue_list.[N].tracker.name
    string    Type Name
  issue_list.[N].order.id
    integer    Order Id
  issue_list.[N].order.name
    string    Order Name
  issue_list.[N].severity.id
    integer    Severity Id
  issue_list.[N].severity.name
    string    Severity Name
  issue_list.[N].priority.id
    integer    Priority Id
  issue_list.[N].priority.name
    string    Priority Name
  issue_list.[N].domain.id
    integer    Domain Id
  issue_list.[N].domain.name
    string    Domain Name
  issue_list.[N].position
    number    Sort Value
  issue_list.[N].module.id
    integer    Module Id
  issue_list.[N].module.name
    string    Module Name
  issue_list.[N].module.path_name
    string    Module path name
  issue_list.[N].assigned_to.id
    integer    User ID.
  issue_list.[N].assigned_to.identifier
    string    Specifies the 32-bit ID of the user.
  issue_list.[N].assigned_to.name
    string    user name
  issue_list.[N].author.id
    integer    User ID.
  issue_list.[N].author.identifier
    string    Specifies the 32-bit ID of the user.
  issue_list.[N].author.name
    string    user name
  issue_list.[N].developer.id
    integer    User ID.
  issue_list.[N].developer.identifier
    string    Specifies the 32-bit ID of the user.
  issue_list.[N].developer.name
    string    user name
  issue_list.[N].closeder.id
    integer    User ID.
  issue_list.[N].closeder.identifier
    string    Specifies the 32-bit ID of the user.
  issue_list.[N].closeder.name
    string    user name
  issue_list.[N].status.id
    integer    Status ID.
  issue_list.[N].status.name
    string    Status Name.
  issue_list.[N].deleted
    boolean    Indicates whether the work item is deleted. The options are false (not deleted) and true (deleted).
  issue_list.[N].is_watcher
    boolean    Indicates whether to follow. The options are false (not followed) and true (followed).
  issue_list.[N].closed_flag
    integer    Closed flag.
  issue_list.[N].created_on
    string    Create time
  issue_list.[N].updated_on
    string    Last updated time
  issue_list.[N].due_date
    string    Iteration estimated end date, which is a long integer timestamp.
  total
    integer    Total number of my work items that meet the criteria
```

## Output Examples

### Successful response example (HTTP 200)

```json
"{\n  \"issue_list\": [\n      {\n          \"id\": 7220820,\n          \"subject\": \"aaa\",\n          \"project\": {\n              \"name\": \"Scrum-ljx-0320\",\n              \"id\": 30387805,\n              \"identifier\": \"\",\n              \"type\": \"scrum\"\n          },\n          \"done_ratio\": 0,\n          \"expected_work_hours\": 0.0,\n          \"actual_work_hours\": 0.0,\n          \"tracker\": {\n              \"id\": 7,\n              \"name\": \"Story\"\n          },\n          \"order\": {\n              \"id\": 1,\n              \"name\": \"1.0\"\n          },\n          \"severity\": {\n              \"id\": 12,\n              \"name\": \"Minor\"\n          },\n          \"priority\": {\n              \"id\": 2,\n              \"name\": \"High\"\n          },\n          \"domain\": {},\n          \"position\": 7220820.0,\n          \"module\": {},\n          \"assigned_to\": {\n              \"id\": 4091,\n              \"name\": \"\"\n          },\n          \"author\": {\n              \"id\": 4091,\n              \"name\": \"\"\n          },\n          \"developer\": {},\n          \"closeder\": {},\n          \"status\": {\n              \"id\": 1,\n              \"name\": \"New\"\n          },\n          \"is_watcher\": false,\n          \"closed_flag\": 0,\n          \"deleted\": false,\n          \"created_on\": \"1681783846000\",\n          \"updated_on\": \"1681783846000\",\n          \"due_date\": \"1684252800000\"\n      }\n  ],\n  \"total\": 1\n}"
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
