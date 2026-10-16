# ExportUserGroupsNew

Exports a user group in an Excel file.

- Service: Workspace (Workspace)
- API Version: v2
- Request: `POST /v3/{{project_id}}/groups/export`

## Options

### System Parameters

See [model-params_en.md](../../model-params_en.md) for the system parameters (region, authentication, output, --cli-jsonInput, etc.) supported by all cloud service commands.

### API Parameters

```text
  --project_id
    required    string    path    Project ID. If not specified, the parent project ID of the specified region will be obtained based on the authentication info, or the cli-project-id in the current profile will be used.
  --group_ids.[N]
    optional    array<string>    body    User group ID list. If this parameter is specified, the intersection of the filtering results is obtained.
  --language
    optional    string    body    Language, which is used for Excel title internationalization.
    * **zh_CN**: Chinese.
    * **en_US**: English.
  --name
    optional    string    body    Keyword for fuzzy search of user groups.
```

## Examples

1. Run `hcloud Workspace ExportUserGroupsNew --skeleton` to generate the JSON skeleton of the request parameters:

```bash
hcloud Workspace ExportUserGroupsNew --skeleton
```

2. Fill in the parameter values according to the skeleton, save it as `request.json` (including path/query/body sections), and pass it via `--cli-jsonInput`:

```json
{
  "body": {
    "group_ids": [
      {}
    ],
    "language": "value",
    "name": "value"
  },
  "path": {
    "project_id": "value"
  }
}
```

```bash
hcloud Workspace ExportUserGroupsNew --cli-profile=profileName --cli-jsonInput=request.json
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
