# ListWorkitems

Querying Work Items Under a Dashboard Project

- Service: ProjectMan (ProjectMan)
- API Version: v4
- Request: `GET /v4/projects/{{project_id}}/work-items`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --created_time_interval
    optional    string    query    Time when a work item is created (start time and end time of the query)
  --limit
    optional    integer    query    The minimum number of records on each page is 1 and the maximum number is 100.
  --offset
    optional    integer    query    The offset starts from 0.
```

## Examples

```bash
hcloud ProjectMan ListWorkitems --cli-profile=profileName --project_id=value
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  work_items.[N].id
    string    Identifies a work item.
  work_items.[N].description
    string    Description
  work_items.[N].actual_work_hours
    number    Indicates the actual person-hours.
  work_items.[N].assigned_user.id
    string    32-bit UUID of a user.
  work_items.[N].assigned_user.name
    string    User Name
  work_items.[N].assigned_user.nick_name
    string    Nickname.
  work_items.[N].author.id
    string    32-bit UUID of a user.
  work_items.[N].author.name
    string    User Name
  work_items.[N].author.nick_name
    string    Nickname.
  work_items.[N].begin_time
    string    Work Item Start Time
  work_items.[N].created_time
    string    Created
  work_items.[N].tags.[N].id
    string    Specifies the label ID.
  work_items.[N].tags.[N].name
    string    Label
  work_items.[N].developer.id
    string    32-bit UUID of a user.
  work_items.[N].developer.name
    string    User Name
  work_items.[N].developer.nick_name
    string    Nickname.
  work_items.[N].assigned_cc_user.[N].id
    string    32-bit UUID of a user.
  work_items.[N].assigned_cc_user.[N].name
    string    User Name
  work_items.[N].assigned_cc_user.[N].nick_name
    string    Nickname.
  work_items.[N].discover_version
    string    Version Where the Problem Is Found
  work_items.[N].end_time
    string    Work Item End Time
  work_items.[N].done_ratio
    string    Work Item Progress Value
  work_items.[N].expected_work_hours
    number    Expected
  work_items.[N].order
    string    Order.
  work_items.[N].parent_work_item_id
    string    ID of the parent work item.
  work_items.[N].release_version
    string    Released Version
  work_items.[N].story_point
    string    Story Point
  work_items.[N].domain.id
    string    Identifies a domain.
  work_items.[N].domain.name
    string    fields
  work_items.[N].iteration.id
    string    Identifies a sprint.
  work_items.[N].iteration.name
    string    Iteration Name
  work_items.[N].module.id
    string    Specifies the module ID.
  work_items.[N].module.name
    string    Module
  work_items.[N].priority
    string    Work Item Priority
  work_items.[N].severity
    string    Severity
    "Information",
    "General",
    "Severe",
    "Fatal"
  work_items.[N].status.id
    string    Status ID.
  work_items.[N].status.name
    string    Status Name
  work_items.[N].subject
    string    Indicates the title of the work item.
  work_items.[N].updated_time
    string    Update time.
  work_items.[N].sequence
    string    Work Item ID
  work_items.[N].important
    string    Indicates the level of severity.
    "Key",
    "Major"
    "General",
    "Tips"
  work_items.[N].custom_fields.[N].field_id
    string    Customized Field ID
  work_items.[N].custom_fields.[N].field_name
    string    Indicates the customized field name.
  work_items.[N].custom_fields.[N].field_type
    string    Customized field type. The value is "Date","Number","DateTime", "MultiLineText","SingleLineText", "Select", "Checkbox".
  work_items.[N].custom_fields.[N].field_option_source
    string    Option source of the customized field. The options are CUSTOM, USER, DOMAIN, ITERATION, MODULE and TAG.
  work_items.[N].custom_fields.[N].value
    string    Customized Field Value,
    (when field_type is Date,Number,DateTime, field_option_source is null, value is a numeric string),
    (if field_type is MultiLineText,SingleLineText, field_option_source is null, value is a text string),
    (If field_type is set to Select and field_option_source is set to CUSTOM, the value is a text string.)
    If field_type is set to Select, field_option_source is set to USER, DOMAIN, ITERATION, MODULE, and tag is set, the value is in JSON format {},
    If field_type is set to Checkbox and field_option_source is set to CUSTOM, the value is a string array [\"aaa\"],
    (If field_type is set to "Checkbox" ,field_option_source, USER, DOMAIN, ITERATION, MODULE, or TAG, the value is a JSON array [{},{}].)
  total
    integer    Total
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "total": 1,
  "work_items": [
    {
      "actual_work_hours": 10,
      "assigned_cc_user": [
        {
          "id": "665b542eb4c14b53a15ead449f28b0ba",
          "name": "devcloud_devcloud_test_01",
          "nick_name": "Tom"
        }
      ],
      "assigned_user": {
        "id": "665b542eb4c14b53a15ead449f28b0ba",
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom"
      },
      "author": {
        "id": "665b542eb4c14b53a15ead449f28b0ba",
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom"
      },
      "begin_time": "1590940800000",
      "created_time": "1590940800000",
      "custom_fields": [
        {
          "field_id": "d25fe91f7f6b489db5f804e66a0",
          "field_name": "User-defined Sample Name",
          "field_option_source": "USER",
          "field_type": "Select",
          "value": "{\"id\":\"d25fe91f7f6b489db5f804e66a0\",\"name\":\"devcloud_test001\",\"nick_name\": \"Tom\"}"
        }
      ],
      "description": "This is a demo description.",
      "developer": {
        "id": "665b542eb4c14b53a15ead449f28b0ba",
        "name": "devcloud_devcloud_test_01",
        "nick_name": "Tom"
      },
      "discover_version": "ProjectMan 8.0.0",
      "domain": {
        "id": "14",
        "name": "Performance"
      },
      "done_ratio": "10%",
      "end_time": "1590940800000",
      "expected_work_hours": 9,
      "id": "4633454879781163008",
      "important": "Prompt",
      "iteration": {
        "id": "456",
        "name": "Iteration 1"
      },
      "module": {
        "id": "456",
        "name": "Project"
      },
      "order": "1",
      "parent_work_item_id": "4633454879781163001",
      "priority": "Low",
      "release_version": "ProjectMan 8.0.0",
      "sequence": "5500756",
      "severity": "Minor",
      "status": {
        "id": "d25fe91f7f6b489db5f804e66ac3b360",
        "name": "Adding entities or relationships"
      },
      "story_point": "0",
      "subject": "Provides an interface for querying work.",
      "tags": [
        {
          "id": "456",
          "name": "Label Example"
        }
      ],
      "updated_time": "1595832054113"
    }
  ]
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
