# ListAuthorizationMailRecord

Queries records of sending emails on application group authorization.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `GET /v1/{{project_id}}/mails`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --app_group_id
    required    string    query    Application group ID.
  --account
    optional    string    query    Username or user group name.
  --limit
    optional    integer    query    The number of records for each query ranges from 1 to 100. The default value is **10**.
  --mail_send_result
    optional    string    query    Email sending result. The value can be **SUCCESS** or **FAIL**.
  --mail_send_type
    optional    string    query    Authorization type. Options: **ADD_GROUP_AUTHORIZATION** (adding group authorization), **DEL_GROUP_AUTHORIZATION** (deleting group authorization), **ADD_GROUP_AUTHORIZATION_SMS** (SMS of adding group authorization), and **DEL_GROUP_AUTHORIZATION_SMS** (SMS of deleting group authorization).
  --offset
    optional    integer    query    Query offset. The default value is **0**.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp ListAuthorizationMailRecord --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp ListAuthorizationMailRecord --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "path": {
    "project_id": "value"
  },
  "query": {
    "account": "value",
    "app_group_id": "value",
    "limit": 1,
    "mail_send_result": "value",
    "mail_send_type": "value",
    "offset": 1
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp ListAuthorizationMailRecord --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output

Successful response (HTTP 200) fields:

```text
  count
    integer    Total
  records.[N].id
    string    Email record ID.
  records.[N].account
    string    User (group).
  records.[N].account_auth_type
    string    User type.
    **USER**: user
    **USER_GROUP**: user group.
  records.[N].account_auth_name
    string    Authorization object name.
  records.[N].app_group_id
    string    Application group ID.
  records.[N].app_group_name
    string    Application group name.
  records.[N].mail_send_type
    string    Authorization type. Options: **ADD_GROUP_AUTHORIZATION** (email of adding group authorization), **DEL_GROUP_AUTHORIZATION** (email of deleting group authorization), **ADD_GROUP_AUTHORIZATION_SMS** (SMS of adding group authorization), and **DEL_GROUP_AUTHORIZATION_SMS** (SMS of deleting group authorization).
  records.[N].mail_send_result
    string    Sends the result.  - **SUCCESS**: sent - **FAIL**: sending failed
  records.[N].error_msg
    string    Error information.
  records.[N].send_at
    string    Publish time.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "count": 0,
  "records": [
    {
      "account": "zhangsan*",
      "account_auth_name": "zhangsan*",
      "account_auth_type": "USER",
      "app_group_id": "1",
      "app_group_name": "Process development application group.",
      "error_msg": "error:",
      "id": "1",
      "mail_send_result": "SUEECESS",
      "mail_send_type": "1",
      "send_at": "2022-03-07T10:40:43.858Z"
    }
  ]
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
