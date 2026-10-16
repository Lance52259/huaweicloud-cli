# ExportUsersNew

Exports users in an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/{{project_id}}/users/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --active_type
    optional    string    body    Activation type, which defaults to activation by users.
    - **USER_ACTIVATE**: activated by users
    - **ADMIN_ACTIVATE**: activated by the administrator
  --description
    optional    string    body    Description. Results of fuzzy query can be exported.
  --enterprise_project_id
    optional    string    body    Enterprise project ID.
  --language
    optional    string    body    Language. The default language is English.
    - **zh_CN**: Chinese
    - **en_US**: English
  --user_name
    optional    string    body    Desktop username. The value contains 1 to 20 characters and cannot contain special characters or start with a digit. Fuzzy search is supported.
  --user_names.[N]
    optional    array<string>    body    Desktop username list.
```

## Examples

1. Run `hcloud Workspace ExportUsersNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUsersNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "active_type": "value",
    "description": "value",
    "enterprise_project_id": "value",
    "language": "value",
    "user_name": "value",
    "user_names": [
      {}
    ]
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportUsersNew --cli-profile=profileName --cli-jsonInput=request.json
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
