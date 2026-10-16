# ListNotificationRecords

Queries notification blocking records.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users/notification-records`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --query_type
    required    string    query    The type used to query notification blocking records related to desktops or desktop pools.
    - **DESKTOP**: Search for notification blocking records related to desktops in the current project.
    - **DESKTOP_POOL**: Search for notification blocking records related to desktop pools in the current project.
  --desktop_name
    optional    string    query    Desktop name.
  --desktop_pool_name
    optional    string    query    Desktop pool name, which must be unique. The desktop name can contain 1 to 255 characters, including uppercase letters, lowercase letters, digits, and hyphens (-).
  --limit
    optional    integer    query    Pagination query. The value ranges from 0 to 1,000 and defaults to **1000**.
  --offset
    optional    integer    query    Where the pagination query starts. The value starts from **0**.
  --sort_field
    optional    string    query    Sorting field, which must be used together with **sort_type**.
    - **operate_time**: sending time.
  --sort_type
    optional    string    query    Sorting type, which defaults to ascending order. This parameter must be used together with **sort_field**.
    - **ASC**: ascending order
    - **DESC**: descending order
  --type
    optional    string    query    Type used to filter notification blocking records that are the same as the SMN notification type.
    - **EMAIL**: Search for notification blocking records by email.
    - **SMS**: Search for notification blocking records by SMS message.
  --user_name
    optional    string    query    Username.
```

## Examples

1. Run `hcloud Workspace ListNotificationRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListNotificationRecords --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "desktop_name": "value",
    "desktop_pool_name": "value",
    "limit": 1,
    "offset": 1,
    "query_type": "value",
    "sort_field": "value",
    "sort_type": "value",
    "type": "value",
    "user_name": "value"
  }
}
```

```bash
hcloud Workspace ListNotificationRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  total_count
    integer    Total number.
  notification_records.[N].project_id
    string    Project ID.
  notification_records.[N].type
    string    SMN sending type. The options are **EMAIL** and **SMS**.
  notification_records.[N].user_name
    string    Username.
  notification_records.[N].desktop_name
    string    Desktop name.
  notification_records.[N].desktop_pool_name
    string    Desktop pool name.
  notification_records.[N].result
    string    Sending result.
  notification_records.[N].error_message
    string    Error message.
  notification_records.[N].operate_time
    string    Operation time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "notification_records": [
    {
      "desktop_name": "desktop",
      "error_message": "The **zhangsan,desktop** information you provided violates relevant laws and regulations. Check and modify the information and try again.",
      "operate_time": "2025-04-15T01:40:23.584Z",
      "project_id": "20b726affecc4411bcdc49a66e3e8f63",
      "result": "FAIL",
      "type": "EMAIL",
      "user_name": "zhangsan"
    },
    {
      "desktop_pool_name": "desktopPool",
      "error_message": "The **lisi,desktopPool** information you provided violates relevant laws and regulations. Check and modify the information and try again.",
      "operate_time": "2025-09-15T01:40:23.584Z",
      "project_id": "20b726affecc4411bcdc49a66e3e8f63",
      "result": "FAIL",
      "type": "SMS",
      "user_name": "lisi"
    }
  ],
  "total_count": 2
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
