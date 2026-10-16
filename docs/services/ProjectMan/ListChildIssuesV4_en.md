# ListChildIssuesV4

Obtains sub-work items.

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/issues/{{issue_id}}/child`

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
hcloud ProjectMan ListChildIssuesV4 --cli-profile=profileName --project_id=value --issue_id=1
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  issues.[N].actual_work_hours
    number    Indicates the actual person-hours.
  issues.[N].assigned_cc_user.[N].user_id
    string    User UUID
  issues.[N].assigned_cc_user.[N].user_num_id
    integer    User Digital ID
  issues.[N].assigned_cc_user.[N].id
    integer    Specifies the user ID.
  issues.[N].assigned_cc_user.[N].name
    string    User Name
  issues.[N].assigned_cc_user.[N].nick_name
    string    Nickname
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
  issues.[N].begin_time
    string    Estimated start time, in the format of year-month-day.
  issues.[N].created_time
    string    Creation time Year-Month-Day Hour:Minute:Second
  issues.[N].creator.user_id
    string    User UUID
  issues.[N].creator.user_num_id
    integer    User Digital ID
  issues.[N].creator.id
    integer    Specifies the user ID.
  issues.[N].creator.name
    string    User Name
  issues.[N].creator.nick_name
    string    Nickname
  issues.[N].custom_fields.[N].name
    string    Custom Attribute
  issues.[N].custom_fields.[N].value
    string    Value of a customized attribute.
  issues.[N].custom_fields.[N].new_name
    string    Custom Attribute
  issues.[N].new_custom_fields.[N].custom_field
    string    Custom Parameter
  issues.[N].new_custom_fields.[N].field_name
    string    Custom Field Name
  issues.[N].new_custom_fields.[N].value
    string    Value of a customized attribute. Use commas (,) to separate multiple values.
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
  issues.[N].domain.id
    integer    Identifies a domain.
  issues.[N].domain.name
    string    fields
  issues.[N].done_ratio
    integer    Work Item Progress Value
  issues.[N].end_time
    string    Estimated end time, in the format of year-month-day.
  issues.[N].expected_work_hours
    number    Expected
  issues.[N].id
    integer    Work Item ID
  issues.[N].project.project_id
    string    Project ID
  issues.[N].project.project_name
    string    Project
  issues.[N].project.project_num_id
    integer    Project ID
  issues.[N].iteration.id
    integer    Identifies a sprint.
  issues.[N].iteration.name
    string    Iteration Name
  issues.[N].module.id
    integer    Specifies the module ID.
  issues.[N].module.name
    string    Module
  issues.[N].name
    string    Title
  issues.[N].parent_issue.id
    integer    Parent Work Item ID
  issues.[N].parent_issue.name
    string    Parent Work Item
  issues.[N].priority.id
    integer    Identifies a priority.
  issues.[N].priority.name
    string    Priority
  issues.[N].order.id
    integer    Work Item Priority Order ID
  issues.[N].order.name
    string    Work Item Priority Order Name
  issues.[N].severity.id
    integer    Identifies a severity.
  issues.[N].severity.name
    string    Indicates the level of severity.
  issues.[N].status.id
    integer    Identifies a status.
  issues.[N].status.name
    string    Event Name
  issues.[N].release_dev
    string    Work Item Release Version
  issues.[N].find_release_dev
    string    Release version that the bug is found
  issues.[N].env.id
    integer    Environment ID
  issues.[N].env.name
    string    Environment Name
  issues.[N].tracker.id
    integer    Type ID
  issues.[N].tracker.name
    string    Object
  issues.[N].updated_time
    string    Update time (year-month-day hour:minute:second)
  issues.[N].closed_time
    string    Close Time Year-Month-Day Hour:Minute:Second
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "issues": [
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
