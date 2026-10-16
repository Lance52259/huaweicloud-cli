# ExportUserGroupUsersNew

Exports users in a user group in an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `GET /v3/{{project_id}}/groups/{{group_id}}/users/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_id
    required    string    path    Desktop user group ID.
  --active_type
    optional    string    query    Activation type.
    - USER_ACTIVATE: The subscriber is activated.
    - ADMIN_ACTIVATE: activated by the administrator
  --description
    optional    string    query    The user description supports fuzzy search.
  --enterprise_project_id
    optional    string    query    Enterprise project ID.
  --group_name
    optional    string    query    User group name.
  --language
    optional    string    query    Language.
    - **zh_CN**: Chinese
    - **en_US**: English
  --user_name
    optional    string    query    The username supports fuzzy search.
  --user_names
    optional    array<string>    query    Username list. Multiple usernames can be queried.
```

## Examples

1. Run `hcloud Workspace ExportUserGroupUsersNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserGroupUsersNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "path": {
    "group_id": "value",
    "project_id": "value"
  },
  "query": {
    "active_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "group_name": "value",
    "language": "value",
    "user_name": "value",
    "user_names": [
      "value1"
    ]
  }
}
```

```bash
hcloud Workspace ExportUserGroupUsersNew --cli-profile=profileName --cli-jsonInput=request.json
```

> **Note**: The authentication, region and other parameters need to be configured via `configure set --cli-profile=profileName`; when the `profileName` is `default`, it can be omitted.
> For more profile configuration, see the [configure set section in system_commands.md](../../system_commands.md#configure-set).

## Output

Successful response (HTTP 200) fields:

```text
  task_id
    string    Export task ID.
```

## Output Examples

### Successful response example (HTTP 200)

```json
{
  "task_id": "string"
}
```

## Common Error Codes

The complete error code table of this service is available in [errors_en.md](errors_en.md).
