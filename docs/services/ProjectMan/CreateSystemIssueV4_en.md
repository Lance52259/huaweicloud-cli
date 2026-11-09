# CreateSystemIssueV4

Users with the IAM fine-grained permission (projectmanConfig:systemSettingField:set) and the permission to create work items in the devcloud project can set the creator of work items.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `POST /v4/projects/{{project_id}}/system/issue`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --creator.user_id
    required    string    body    ID of the creator of a specified work item.
  --name
    required    string    body    Title
  --priority_id
    required    integer    body    Priority,
    1: low,
    In 2,
    3 high,
  --tracker_id
    required    integer    body    Work item type. The options are as follows: 2: task; 3: defect /Bug,5Epic,6Feature,7Story.
    The value 5 can only be the parent work item type of 6.
    6 can only be the parent work item type of 7.
    The value 7 can only be the parent of 2 or 3.
  --actual_work_hours
    optional    number    body    Indicates the actual person-hours.
  --assigned_id
    optional    integer    body    Handler ID, which corresponds to the numeric ID of the user information.
  --begin_time
    optional    string    body    Start time, in the format of year-month-day.
  --custom_fields.[N].name
    optional    string    body    Custom Field
  --custom_fields.[N].value
    optional    string    body    Indicates the customized field value.
  --description
    optional    string    body    Description
  --developer_id
    optional    integer    body    Developer ID, which corresponds to the numeric ID of user information.
  --domain_id
    optional    integer    body    ID domain,
    14'Performance',
    15'Function',
    16'Reliability'
    17'Cyber security'
    18'Maintainability'
    19'Other DFX'
    20'Availability'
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
  --new_custom_fields.[N].custom_field
    optional    string    body    Custom Parameter
  --new_custom_fields.[N].custom_field
    optional    string    body    Custom Parameter
  --new_custom_fields.[N].field_name
    optional    string    body    Custom Field Name
  --new_custom_fields.[N].field_name
    optional    string    body    Custom Field Name
  --new_custom_fields.[N].value
    optional    string    body    Value of a customized attribute. Use commas (,) to separate multiple values.
  --new_custom_fields.[N].value
    optional    string    body    Value of a customized attribute. Use commas (,) to separate multiple values.
  --parent_issue_id
    optional    integer    body    ID of the parent work item. This parameter is mandatory when a child work item is created. The value of tracker_id of the parent work item cannot be 2 or 3.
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
    6 rejected,
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud ProjectMan CreateSystemIssueV4 --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud ProjectMan CreateSystemIssueV4 --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
    "actual_work_hours": 8,
    "assigned_id": 4091,
    "begin_time": "2020-09-12",
    "creator": {
      "user_id": "a360371833bf4c558f796fd707b44daf"
    },
    "custom_fields": [
      {
        "name": "custom_field16",
        "value": "1,2"
      }
    ],
    "description": "Chinese corresponds to English.",
    "developer_id": 4091,
    "domain_id": 14,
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
    "severity_id": 12,
    "status_id": 1,
    "tracker_id": 7
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud ProjectMan CreateSystemIssueV4 --cli-profile=profileName --cli-jsonInput=request.json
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
    string    Start time, in the format of year-month-day.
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
    string    End time, in the format of year-month-day.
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
  parent_issue.id
    integer    Parent Work Item ID
  parent_issue.name
    string    Parent Work Item
  priority.id
    integer    Identifies a priority.
  priority.name
    string    Priority
  severity.id
    integer    Identifies a severity.
  severity.name
    string    Indicates the level of severity.
  status.id
    integer    Status ID.
  status.name
    string    Status Name
  tracker.id
    integer    Type ID
  tracker.name
    string    Object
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
  "expected_work_hours": 9,
  "id": 4567,
  "iteration": {
    "id": 456,
    "name": "Iteration 1"
  },
  "module": {
    "id": 456,
    "name": "Project"
  },
  "new_custom_fields": [
    {
      "custom_field": "custom_field16",
      "field_name": "field_name",
      "value": "Check box 1, Check box 2"
    }
  ],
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
  }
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
