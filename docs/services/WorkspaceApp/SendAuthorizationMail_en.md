# SendAuthorizationMail

Resends an email on application group authorization (based on authorization email records).

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/mails/actions/send`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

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

1. Run `hcloud WorkspaceApp SendAuthorizationMail --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp SendAuthorizationMail --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "records": [
      {
        "account": "value",
        "account_auth_name": "value",
        "account_auth_type": "value",
        "app_group_id": "value",
        "app_group_name": "value",
        "error_msg": "value",
        "id": "value",
        "mail_send_result": "value",
        "mail_send_type": "value",
        "send_at": "value"
      }
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp SendAuthorizationMail --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
