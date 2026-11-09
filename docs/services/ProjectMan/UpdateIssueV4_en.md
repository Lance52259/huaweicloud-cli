# UpdateIssueV4

Updating a Work Item

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `PUT /v4/projects/{{project_id}}/issues/{{issue_id}}`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Identifies a work item.
  --actual_work_hours
    optional    number    body    Indicates the actual person-hours.
  --assigned_id
    optional    integer    body    Handler ID, which corresponds to the numeric ID of the user information.
  --begin_time
    optional    string    body    Start time, in the format of year-month-day.
  --description
    optional    string    body    Details
  --developer_id
    optional    integer    body    Developer ID, which corresponds to the numeric ID of user information.
  --domain_id
    optional    integer    body    Identifies a domain.
  --done_ratio
    optional    integer    body    Work Item Progress Value
  --end_time
    optional    string    body    End time, in the format of year-month-day.
  --expected_work_hours
    optional    number    body    Expected
  --iteration_id
    optional    integer    body    Identifies a sprint.
  --module_id
    optional    integer    body    Specifies the module ID.
  --name
    optional    string    body    Title
  --new_custom_fields.[N].custom_field
    optional    string    body    Custom Parameter
  --new_custom_fields.[N].field_name
    optional    string    body    Custom Field Name
  --new_custom_fields.[N].value
    optional    string    body    Value of a customized attribute. Use commas (,) to separate multiple values.
  --parent_issue_id
    optional    integer    body    ID of the parent work item.
  --priority_id
    optional    integer    body    Priority,
    1: low,
    In 2,
    3 high,
  --severity_id
    optional    integer    body    Importance,
    10 key,
    11 important,
    12 general,
    13 Prompt,
  --status_id
    optional    integer    body    Status ID,
    New 1,
    2 in progress,
    3 resolved,
    4 in the test,
    5 closed,
    6 resolved,
  --tracker_id
    optional    integer    body    Work item type. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan UpdateIssueV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan UpdateIssueV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actual_work_hours": 8,
    "assigned_id": 4091,
    "begin_time": "2020-09-12",
    "description": "Chinese corresponds to English.",
    "developer_id": 4091,
    "domain_id": 36589,
    "done_ratio": 0,
    "end_time": "2020-09-19",
    "expected_work_hours": 8,
    "iteration_id": 32145,
    "module_id": 123,
    "name": "Internationalization Rectification",
    "new_custom_fields": [
      {
        "custom_field": "custom_field16",
        "field_name": "field_name",
        "value": "Check box 1, Check box 2"
      }
    ],
    "parent_issue_id": 4568,
    "priority_id": 1,
    "severity_id": 10,
    "status_id": 1,
    "tracker_id": 7
  },
  "path": {
    "issue_id": 1,
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan UpdateIssueV4 --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  actual_work_hours
    number    Indicates the actual person-hours.
  assigned_cc_user.[N].user_id
    string    User UUID
  assigned_cc_user.[N].user_num_id
    integer    User Digital ID
  assigned_cc_user.[N].id
    integer    Specifies the user ID.
  assigned_cc_user.[N].name
    string    User Name
  assigned_cc_user.[N].nick_name
    string    Nickname
  assigned_user.user_id
    string    User UUID
  assigned_user.user_num_id
    integer    User Digital ID
  assigned_user.id
    integer    Specifies the user ID.
  assigned_user.name
    string    User Name
  assigned_user.nick_name
    string    Nickname
  begin_time
    string    Estimated start time, in the format of year-month-day.
  created_time
    string    Creation time Year-Month-Day Hour:Minute:Second
  creator.user_id
    string    User UUID
  creator.user_num_id
    integer    User Digital ID
  creator.id
    integer    Specifies the user ID.
  creator.name
    string    User Name
  creator.nick_name
    string    Nickname
  custom_fields.[N].name
    string    Custom Attribute
  custom_fields.[N].value
    string    Value of a customized attribute.
  custom_fields.[N].new_name
    string    Custom Attribute
  new_custom_fields.[N].custom_field
    string    Custom Parameter
  new_custom_fields.[N].field_name
    string    Custom Field Name
  new_custom_fields.[N].value
    string    Value of a customized attribute. Use commas (,) to separate multiple values.
  developer.user_id
    string    User UUID
  developer.user_num_id
    integer    User Digital ID
  developer.id
    integer    Specifies the user ID.
  developer.name
    string    User Name
  developer.nick_name
    string    Nickname
  domain.id
    integer    Identifies a domain.
  domain.name
    string    fields
  done_ratio
    integer    Work Item Progress Value
  end_time
    string    Estimated end time, in the format of year-month-day.
  expected_work_hours
    number    Expected
  id
    integer    Work Item ID
  project.project_id
    string    Project ID
  project.project_name
    string    Project
  project.project_num_id
    integer    Project ID
  iteration.id
    integer    Identifies a sprint.
  iteration.name
    string    Iteration Name
  module.id
    integer    Specifies the module ID.
  module.name
    string    Module
  name
    string    Title
  parent_issue.id
    integer    Parent Work Item ID
  parent_issue.name
    string    Parent Work Item
  priority.id
    integer    Identifies a priority.
  priority.name
    string    Priority
  order.id
    integer    Work Item Priority Order ID
  order.name
    string    Work Item Priority Order Name
  severity.id
    integer    Identifies a severity.
  severity.name
    string    Indicates the level of severity.
  status.id
    integer    Identifies a status.
  status.name
    string    Event Name
  release_dev
    string    Work Item Release Version
  find_release_dev
    string    Release version that the bug is found
  env.id
    integer    Environment ID
  env.name
    string    Environment Name
  tracker.id
    integer    Type ID
  tracker.name
    string    Object
  updated_time
    string    Update time (year-month-day hour:minute:second)
  closed_time
    string    Close Time Year-Month-Day Hour:Minute:Second
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "actual_work_hours": 0,
  "assigned_cc_user": [
    {
      "id": 4091,
      "name": "devcloud_devcloud_test_01",
      "nick_name": "Tom",
      "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
      "user_num_id": 1223
    }
  ],
  "assigned_user": {
    "id": 4091,
    "name": "devcloud_devcloud_test_01",
    "nick_name": "Tom",
    "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
    "user_num_id": 1223
  },
  "begin_time": "2020-09-12",
  "closed_time": "2020-09-15 14:40:11",
  "created_time": "2020-09-13 14:40:11",
  "creator": {
    "id": 4091,
    "name": "devcloud_devcloud_test_01",
    "nick_name": "Tom",
    "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
    "user_num_id": 1223
  },
  "custom_fields": [
    {
      "name": "customField16",
      "new_name": "custom_field16",
      "value": "Multi-select checkbox"
    }
  ],
  "developer": {
    "id": 4091,
    "name": "devcloud_devcloud_test_01",
    "nick_name": "Tom",
    "user_id": "6d9b5b7052b549e79145ef218ec1cb6d",
    "user_num_id": 1223
  },
  "domain": {
    "id": 14,
    "name": "Performance"
  },
  "done_ratio": 0,
  "end_time": "2020-09-19",
  "env": {
    "id": 36,
    "name": "Test"
  },
  "expected_work_hours": 9,
  "find_release_dev": "0728",
  "id": 4567,
  "iteration": {
    "id": 456,
    "name": "Iteration 1"
  },
  "module": {
    "id": 456,
    "name": "Project"
  },
  "name": "Internationalization Rectification",
  "new_custom_fields": [
    {
      "custom_field": "custom_field16",
      "field_name": "field_name",
      "value": "Check box 1, Check box 2"
    }
  ],
  "order": {
    "id": 1,
    "name": "1"
  },
  "parent_issue": {
    "id": 123,
    "name": "The function of querying project members is provided."
  },
  "priority": {
    "id": 1,
    "name": "Low"
  },
  "project": {
    "project_id": "526cefde62004de2b62b5e8dd2c2b3af",
    "project_name": "testDemo",
    "project_num_id": 78953
  },
  "release_dev": "0727",
  "severity": {
    "id": 12,
    "name": "Minor"
  },
  "status": {
    "id": 1,
    "name": "Adding entities or relationships"
  },
  "tracker": {
    "id": 7,
    "name": "story"
  },
  "updated_time": "2020-09-14 14:40:11"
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
