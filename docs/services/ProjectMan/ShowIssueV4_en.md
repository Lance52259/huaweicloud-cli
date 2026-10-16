# ShowIssueV4

Querying Work Item Details

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/{{issue_id}}`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --issue_id
    required    integer    path    Identifies a work item.
```

## Examples

```bash
hcloud ProjectMan ShowIssueV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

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
  new_custom_fields.[N]
    array<string>    Attribute Value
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
  story_point.id
    integer    Story point ID.
  story_point.name
    string    Story point Name.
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
  severity.id
    integer    Identifies a severity.
  severity.name
    string    Indicates the level of severity.
  status.id
    integer    Identifies a status.
  status.name
    string    Status Name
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
  description
    string    Description
  order.id
    integer    Sequence ID
  order.name
    string    Sequence Value
  accessories.[N].attachment_id
    integer    Specifies the attachment ID.
  accessories.[N].issue_id
    integer    Work Shoes ID
  accessories.[N].creator_num_id
    integer    Creator ID.
  accessories.[N].created_date
    string    Attachment Creation Time
  accessories.[N].file_name
    string    File Name During Upload
  accessories.[N].container_type
    string    Specifies the attachment ID.
  accessories.[N].disk_file_name
    string    Attachment name.
  accessories.[N].digest
    string    Specifies the attachment ID.
  accessories.[N].disk_directory
    string    Attachment Path
  accessories.[N].creator_id
    string    UUID of the created user.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "accessories": [
    {
      "attachment_id": 123444,
      "container_type": "issue",
      "created_date": "2021-12-15 15:57:16",
      "creator_id": "a360371833bf4c558f796fd707b44daf",
      "creator_num_id": 123444,
      "digest": 123444,
      "disk_directory": 123444,
      "disk_file_name": "f0ef7216-fd05-40d4-8dea-6e6057739bb7.jpg",
      "file_name": "res.jpg",
      "issue_id": 123444
    }
  ],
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
  "description": "Description Example",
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
      "description": "Multi-line text description",
      "field_name": "Example of Multi-Line Text",
      "field_type": "textArea",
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
  "story_point": {
    "id": 3,
    "name": 1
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
