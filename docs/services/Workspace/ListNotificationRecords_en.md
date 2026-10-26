# ListNotificationRecords

Queries notification blocking records.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v2/{{project_id}}/users/notification-records`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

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

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud Workspace ListNotificationRecords --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ListNotificationRecords --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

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

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud Workspace ListNotificationRecords --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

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
