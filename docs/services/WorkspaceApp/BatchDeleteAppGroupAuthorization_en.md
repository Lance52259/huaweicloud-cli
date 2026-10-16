# BatchDeleteAppGroupAuthorization

Removes specified users from application group authorization. Then, the removed users cannot access the application group. If the operation is repeated, the operation is successful.

- Service: WorkspaceApp (WorkspaceApp)
- API Version: v1
- Request: `POST /v1/{{project_id}}/app-groups/actions/batch-delete-authorization`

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
  --accounts.[N].account
    required    string    body    Username or user group name. The type is determined by **account_type**.
    **USER**: username
    **USER_GROUP**: user group name
  --accounts.[N].account_type
    required    string    body    User type.
    **USER**: user
    **USER_GROUP**: user group.
  --app_group_ids.[N]
    required    array<string>    body    Application group ID. A maximum of 10 application groups can be operated at a time.
  --accounts.[N].domain
    optional    string    body    Domain name.
  --accounts.[N].email
    optional    string    body    Email.
  --accounts.[N].id
    optional    string    body    User ID or user group ID. The type is determined by **account_type**.
    For the user group type, the user group ID is required.
    **USER**: user ID
    **USER_GROUP**: user group ID
  --accounts.[N].platform_type
    optional    string    body    Platform type. Options:
    - **AD** - AD domain
    - **LOCAL** - LiteAS
    - **SYSTEM** - system built-in.
  --accounts.[N].telephone_number
    optional    string    body    Mobile phone.
```

## Examples

1. Run `hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "accounts": [
      {
        "account": "value",
        "account_type": "value",
        "domain": "value",
        "email": "value",
        "id": "value",
        "platform_type": "value",
        "telephone_number": "value"
      }
    ],
    "app_group_ids": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud WorkspaceApp BatchDeleteAppGroupAuthorization --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

No successful response structure information in the spec. Please supplement it and regenerate.

## Output Examples

No Response information in the spec. Please supplement it and regenerate.

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
