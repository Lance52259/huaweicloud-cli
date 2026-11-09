# SendAuthorizationMail

Resends an email on application group authorization (based on authorization email records).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/mails/actions/send`

## Options

### Global Parameters

See the [global parameters section in README.md](../../README.md#全局参数) for the global parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### Operation Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --X-Language
    optional    string    header    Language. Options:
    - **zh-cn**: Chinese
    - **en-us**: English
    - **fr-fr**: French.
  --records.[N].id
    required    string    body    Email record ID.
  --records.[N].account
    optional    string    body    User (group).
  --records.[N].account_auth_name
    optional    string    body    Authorization object name.
  --records.[N].account_auth_type
    optional    string    body    User type.
    **USER**: user
    **USER_GROUP**: user group.
  --records.[N].app_group_id
    optional    string    body    Application group ID.
  --records.[N].app_group_name
    optional    string    body    Application group name.
  --records.[N].error_msg
    optional    string    body    Error information.
  --records.[N].mail_send_result
    optional    string    body    Sends the result.  - **SUCCESS**: sent - **FAIL**: sending failed
  --records.[N].mail_send_type
    optional    string    body    Authorization type. Options: **ADD_GROUP_AUTHORIZATION** (email of adding group authorization), **DEL_GROUP_AUTHORIZATION** (email of deleting group authorization), **ADD_GROUP_AUTHORIZATION_SMS** (SMS of adding group authorization), and **DEL_GROUP_AUTHORIZATION_SMS** (SMS of deleting group authorization).
  --records.[N].send_at
    optional    string    body    Publish time.
```

## Examples

1. **Generate the JSON skeleton of the operation parameters**

Run `hcloud WorkspaceApp SendAuthorizationMail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp SendAuthorizationMail --skeleton
```

2. **Fill in parameter values and save the JSON file**

Open the JSON skeleton file, fill in the parameter values you need according to the parameter descriptions, then delete the descriptions and keep only the JSON, and save the file:

```json
{
  "body": {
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
  },
  "path": {
    "project_id": "value"
  }
}
```

3. **Call the API using the JSON file**

Call the API using the saved JSON file as input:

```bash
hcloud WorkspaceApp SendAuthorizationMail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.

## Output


## Output Examples


## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
